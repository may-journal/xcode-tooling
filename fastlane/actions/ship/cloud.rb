module Ship
  # Nothing tells which commit made a version's build.
  Unknown = Class.new(FastlaneCore::Interface::FastlaneError)

  # What Xcode Cloud built. It is the only uploader, and a build has the number of its run.
  class Cloud
    # A build that Apple gives to the team's own testers, and never to App Review.
    INTERNAL = "INTERNAL_ONLY".freeze

    # Apple's other name for a platform, in a workflow.
    PLATFORMS = { "MAC_OS" => "MACOS" }.freeze

    # How a run ends. Every other state is on its way.
    ENDED = %w[SUCCEEDED FAILED ERRORED CANCELED SKIPPED].freeze

    def initialize(connect, workflow)
      @connect = connect
      @workflow = workflow
      @runs = "v1/ciWorkflows/#{workflow['id']}/buildRuns"
    end

    # The builds of a release by platform, or why they are not there yet. A newer merge cancels a run, so any run of
    # the release counts, and the oldest one that succeeded wins. A run that failed stops the lane.
    def builds(release, platforms)
      ends = runs_of(release).map do |run|
        ended = state(run)
        return sort(run, release.version, platforms) if ended == "SUCCEEDED"

        [run, ended]
      end
      run, ended = ends.find { |_, one| !ENDED.include?(one) } || ends.last
      return "Xcode Cloud has no run of #{release.short} yet" unless run
      return "#{name(run)} is #{ended}" unless ENDED.include?(ended)
      return "#{name(run)} is CANCELED, and the newer run that took its place is not there yet" if replaced?(run) && !release.changed?

      Store::UI.user_error!("#{name(run)} ended #{ended}; run it again in Xcode Cloud, or merge a fix and run ship again")
    end

    # Stops when the workflow makes builds that App Review never takes.
    def check_workflow(platforms)
      wanted = platforms.map { |one| PLATFORMS.fetch(one, one) }
      closed = (@workflow.dig("attributes", "actions") || []).select do |one|
        one["buildDistributionAudience"] == INTERNAL && wanted.include?(one["platform"])
      end
      return if closed.empty?

      Store::UI.user_error!("The Xcode Cloud workflow builds #{closed.map { |one| one['platform'] }.join(', ')} for internal testing " \
                            "only, which Apple never takes to the App Store; set that archive to TestFlight and App Store")
    end

    # The number and the commit of the run that made a version's build.
    def source(version)
      build = @connect.get("Build", "v1/appStoreVersions/#{version['id']}/build")
      raise Unknown.new, "#{Store::Listing.label(version)} has no build in App Store Connect, so its commit is unknown" unless build

      number = build.dig("attributes", "version").to_i
      # Runs come newest first, so an older number ends the search.
      run = @connect.all("Cloud runs", @runs, { limit: 200, sort: "-number" }) { |one| one.dig("attributes", "number") <= number }
      return [number, commit(run)] if run && run.dig("attributes", "number") == number && made?(run, build)

      raise Unknown.new, "No Xcode Cloud run made build #{number} of #{Store::Listing.label(version)}, so its commit is unknown; tag it by hand"
    end

    private

    # The release's runs, with the oldest first. A merge is among the newest runs, so this reads one page alone.
    def runs_of(release)
      runs = @connect.get("Cloud runs", @runs, { limit: 200, sort: "-number" }).reverse
      commits = release.made_by(runs.map { |run| commit(run) })
      runs.select { |run| commits.include?(commit(run)) }
    end

    # How far a run is. Its TestFlight steps can wait days for Beta App Review, and the builds are there before them.
    def state(run)
      progress, ended = run["attributes"].values_at("executionProgress", "completionStatus")
      return ended || progress if ended == "SUCCEEDED" || progress == "PENDING"

      steps = steps_of(run)
      bad = steps.compact - ["SUCCEEDED"]
      return ended || bad.first unless bad.empty?

      steps.empty? || steps.include?(nil) ? ended || progress : "SUCCEEDED"
    end

    # How each step ended that is not a TestFlight one, with nil for one that has not.
    def steps_of(run)
      steps = @connect.all("Cloud steps", "v1/ciBuildRuns/#{run['id']}/actions").map { |step| step["attributes"] }
      steps.reject { |step| step["name"].start_with?("TestFlight") }.map { |step| step["completionStatus"] }
    end

    def replaced?(run)
      run.dig("attributes", "cancelReason") == "AUTOMATICALLY_BY_NEWER_BUILD"
    end

    def name(run)
      "Xcode Cloud run #{run.dig('attributes', 'number')} of #{commit(run)[0, 7]}"
    end

    def commit(run)
      run.dig("attributes", "sourceCommit", "commitSha")
    end

    def builds_of(run)
      @connect.builds("v1/ciBuildRuns/#{run['id']}/builds")
    end

    def made?(run, build)
      builds_of(run).any? { |one| one["id"] == build["id"] }
    end

    def sort(run, version, platforms)
      found = builds_of(run).to_h { |build| [build["train"]["platform"], build] }
      platforms.each do |platform|
        words = "#{name(run)}: the #{Store::PLATFORMS[platform]} build"
        build = found[platform] || (return "#{words} is not in App Store Connect yet")
        check(words, build, version)
        return "#{words} is PROCESSING" if build.dig("attributes", "processingState") == "PROCESSING"
      end
      found
    end

    def check(words, build, version)
      state, audience = build["attributes"].values_at("processingState", "buildAudienceType")
      Store::UI.user_error!("#{words} is #{state}") unless %w[PROCESSING VALID].include?(state)
      Store::UI.user_error!("#{words} is for internal testing only, which Apple never takes to the App Store") if audience == INTERNAL
      train = build["train"]["version"]
      return if Gem::Version.new(train) == Gem::Version.new(version)

      Store::UI.user_error!("#{words} is version #{train}, and the release is #{version}")
    end
  end
end
