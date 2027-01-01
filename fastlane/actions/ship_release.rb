require "tmpdir"
require_relative "store"
require_relative "ship/cloud"
require_relative "ship/listing"
require_relative "ship/release"
require_relative "ship/repo"
require_relative "ship/version"

module Fastlane
  module Actions
    # Takes a release from its file on main to the App Store. App Review takes days, so the first run ends at the
    # submission, and a later one tags the commit. Every run goes through every step, and skips what is done.
    class ShipReleaseAction < Action
      NEXT = "Once Apple releases it, the next push to main tags it, or a new run of this lane".freeze

      def self.run(params)
        # The upload in store/ calls fastlane through the store action, which no lane started here.
        StoreAction.runner = runner
        new(params).run
      end

      def initialize(params)
        super()
        @params = params
        @steps = Store::Steps.new(dry_run: params[:dry_run])
        @connect = Store::Connect.new(params[:app])
        @repo = Ship::Repo.new(File.dirname(FastlaneCore::FastlaneFolder.path))
        @cloud = Ship::Cloud.new(@connect, params[:workflow])
      end

      def run
        return follow_all if @params[:only_tag] && !@params[:release]

        take_up(@params[:release] || Ship::Release.newest(@repo), @params[:commit])
        unless @params[:only_tag]
          is_news = !@params[:since] || !@release.unchanged_since?(@params[:since])
          is_news ? send_to_review : send_nothing
        end
        follow unless @params[:only_submit]
      end

      # Whether the app has no release file yet, so a workflow has nothing to do.
      def self.idle?(root)
        Ship::Release.files(Ship::Repo.new(root)).empty?
      end

      def self.description
        "Ships the release that a file on main describes, and skips each step that is done"
      end

      def self.available_options
        { app: "The app's record", key: "The API key", workflow: "The Xcode Cloud workflow",
          release: "The release file; the newest one if not given", commit: "What to ship, if not the last change of the release",
          since: "Where main was before a push, which sends nothing if the App Store shows no change since",
          dry_run: "Print each step and send nothing", only_tag: "Do only what follows Apple's release",
          only_submit: "Stop once the release is in review", wait: "Minutes to wait for the build",
          every: "Seconds between two looks at the build" }.map do |name, says|
          FastlaneCore::ConfigItem.new(key: name, description: says, optional: true, sensitive: name == :key,
                                       skip_type_validation: true)
        end
      end

      def self.is_supported?(_platform)
        true
      end

      private

      def take_up(file, commit = nil)
        @release = Ship::Release.new(@repo, file: file, commit: commit)
        Store::UI.header("Release #{@release.version} from #{@release.short}")
        @versions = Store::PLATFORMS.keys.map { |one| Ship::Version.new(@connect, @steps, one, @release.version) }.select(&:ships?)
        Store::UI.user_error!("The app has no version in App Store Connect; only the owner can add its first") if @versions.empty?
      end

      # The next release's file can reach main before the last release has its tag, so this looks at every release since
      # the newest tag. One from before this lane may have no build that it can find, and must not hold up the newest.
      def follow_all
        files = Ship::Release.files(@repo)
        since = @repo.newest_tag
        files = files.select { |file| Ship::Release.number(file) >= since } + [files.last] if since
        failed = []
        files.uniq.each do |file|
          take_up(file)
          follow
        rescue FastlaneCore::Interface::FastlaneError => e
          Store::UI.important(e.message)
          failed << e.message unless e.is_a?(Ship::Unknown) && file != files.last
        end
        Store::UI.user_error!(failed.join("; ")) unless failed.empty?
      end

      # What comes after Apple's release: the tag, then the pull request for the next version.
      def follow
        waiting = @versions.reject(&:released?)
        return Store::UI.important("No tag yet: #{waiting.map(&:status).join(', ')}. #{NEXT}") unless waiting.empty?

        tag
        @steps.take("pull request for version #{Ship::Repo.after(@release.version)}", done: @repo.raised?(@release.version)) do
          @repo.raise_after(@release.version)
        end
      end

      # A push that changed only the website's words, or an older release, must neither send anything nor fail. A release
      # that an earlier run left halfway then waits for a hand start, which names no commit to compare with.
      def send_nothing
        Store::UI.success("Nothing to send: this push changed nothing that the App Store shows of #{@release.version}")
        unsent = @versions.select { |version| version.open? || version.joined? }
        return if unsent.empty?

        Store::UI.important("Not in review yet: #{unsent.map(&:status).join(', ')}. Start ship by hand to send it")
      end

      def send_to_review
        @versions.each(&:check)
        @versions.each { |version| check_sent(version) }
        check_builds(@versions.select(&:open?).map(&:platform))
        Dir.mktmpdir("release") do |folder|
          @repo.unpack(@release.commit, folder)
          listing = Ship::Listing.new(@connect, @steps, key: @params[:key], words: @release.in_words(folder),
                                                       pictures: @release.pictures(folder))
          @versions.each(&:open)
          @versions.each { |version| listing.send_words(version) }
          @versions.each { |version| listing.send_pictures(version) }
        end
        attach
        @versions.each(&:submit)
      end

      # Stops before the first write if the builds of these platforms can never go to App Review. The builds count if they
      # are there, and the workflow that makes them if not.
      def check_builds(platforms)
        return if platforms.empty?

        @release.check_project
        @cloud.check_workflow(platforms) if look(platforms).is_a?(String)
      end

      # A version in a submission is locked. It may go on only with what this release's commit built.
      def check_sent(version)
        return if version.open? || version.released?

        built = @cloud.source(version.record).last
        return if @release.made?(built)

        where, step = if version.joined?
                        ["waits in a submission", "Remove it from the submission in App Store Connect, then run ship again"]
                      else
                        ["is in review", "It goes out as it is, unless the owner takes it out of review in App Store Connect"]
                      end
        Store::UI.user_error!("#{version.label} #{where} with the build of #{built[0, 7]}, and the release is now #{@release.short}. #{step}")
      end

      def attach
        open, sent = @versions.partition(&:open?)
        sent.each { |version| @steps.take("#{version.label} build", done: true) }
        return if open.empty?

        builds = wait_for_builds(open.map(&:platform))
        listing = Store::Listing.new(@connect, steps: @steps)
        open.each do |version|
          next @steps.take("#{version.label} build of #{@release.short}") if builds.is_a?(String) || version.record.nil?

          listing.attach(version.record, builds[version.platform])
        end
      end

      # The builds by platform. A dry run looks once, and gives the reason that they are not there.
      def wait_for_builds(platforms)
        ends = Time.now + (@params[:wait] || 120).to_f * 60
        loop do
          found = look(platforms)
          return found unless found.is_a?(String)

          Store::UI.message(found)
          return found if @params[:dry_run]

          Store::UI.user_error!("#{found}, and the wait is over; run ship again") if Time.now > ends
          sleep((@params[:every] || 60).to_f)
        end
      end

      # An outage at Apple says nothing about the build, so the wait goes on.
      def look(platforms)
        @cloud.builds(@release, platforms)
      rescue Store::Away => e
        e.message
      end

      # The tag names the commit that Apple released, whatever the file's last commit is. Two platforms can differ after
      # a fix for one, and the newer build holds both.
      def tag
        held = @repo.tagged(@release.version)
        commit = held || @versions.map { |version| @cloud.source(version.record) }.max.last
        @steps.take("tag v#{@release.version} at #{commit[0, 7]}", done: held) { @repo.tag(@release.version, commit) }
      end
    end
  end
end
