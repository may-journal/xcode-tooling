require "json"

module Ship
  # One release: its version, the commit it ships, and the words and pictures as that commit holds them. All of it
  # comes from git, so a run days later sends and tags the same thing.
  class Release
    FOLDER = "marketing/releases".freeze

    attr_reader :version, :commit

    # Every release file on main, with the newest version last.
    def self.files(repo)
      files = repo.git("ls-tree", "--name-only", Repo::MAIN, "#{FOLDER}/").lines(chomp: true)
      files.select { |file| file =~ %r{/\d+(\.\d+)*\.json$} }.sort_by { |file| number(file) }
    end

    def self.newest(repo)
      files(repo).last || Store::UI.user_error!("No release file in #{FOLDER} on main")
    end

    def self.number(file)
      Gem::Version.new(File.basename(file, ".json"))
    end

    # Without a commit, it is the last one on main that changed what the App Store shows of the release.
    def initialize(repo, file:, commit: nil)
      @repo = repo
      @file = file
      @version = File.basename(file, ".json")
      @commit = commit ? repo.git("rev-parse", "#{commit}^{commit}") : last_change
      is_there = @commit && repo.on_main?(@commit) && repo.holds?(@commit, file)
      Store::UI.user_error!("#{file} is not on main; only what is merged ships") unless is_there
      @data = shown(@commit)
      Store::UI.user_error!("#{file} is no JSON object at #{short}") unless @data.is_a?(Hash)
      Store::UI.user_error!("#{file} says that it is release #{@data['release']}") unless @data["release"] == @version
    end

    def short
      commit[0, 7]
    end

    # Whether a build of this commit is this release. A later one counts if the release reads the same there.
    def made?(built)
      built == commit || same?(commit, built)
    end

    # Whether main has shown the App Store nothing new of this release since an earlier commit of main.
    def unchanged_since?(earlier)
      same?(earlier, Repo::MAIN)
    end

    # Which of these commits are this release on main, as main is now.
    def made_by(commits)
      (commits & [commit, *@repo.later(commit)]).select { |one| made?(one) }
    end

    # Whether main holds another release or listing by now, so no new build can be this one.
    def changed?
      !made?(Repo::MAIN)
    end

    # The app must build as this version, or no build could ever join it.
    def check_project
      built = @repo.projects(commit).values.flat_map { |text| text.scan(Repo::VERSION).map { |found| found[2] } }.uniq
      return if built.any? { |one| Repo.same?(one, version) }

      Store::UI.user_error!("The app is version #{built.join(', ')} at #{short}, so it has no build of #{version}; " \
                            "set MARKETING_VERSION in the pull request of the release file")
    end

    # Whether any feature shows in the App Store. If none does, the version keeps the pictures of the last one.
    def pictures?
      @data["features"].any? { |feature| feature["show"].include?("store") }
    end

    def in_words(folder)
      words = File.join(folder, "fastlane", "metadata")
      Store::UI.user_error!("No fastlane/metadata at #{short}; a release needs its words there") unless Dir.exist?(words)
      words
    end

    # The pictures by platform and set, from a folder that holds the commit's files.
    def pictures(folder)
      return {} unless pictures?

      config = JSON.parse(Store.read(File.join(folder, "fastlane", "screenshots.json")))
      Store::Upload.pictures(config, File.join(folder, FOLDER, version))
    end

    private

    # What the App Store shows of a release beside its file. The workflow in the README starts on these and the file.
    def paths
      ["#{FOLDER}/#{version}", "fastlane/metadata", "fastlane/screenshots.json"]
    end

    # Main reads the same from one of its changes to the next, so each is compared with the one before it.
    def last_change
      changes = @repo.changes(@file, *paths)
      newest, = changes.each_cons(2).find { |later, earlier| !same?(earlier, later) }
      newest || changes.last
    end

    # Whether a commit comes after another one, and the App Store would show the same release from both.
    def same?(earlier, later)
      @repo.unchanged?(earlier, later, *paths) && shown(earlier) == shown(later)
    end

    # The release file's values at a commit without the words that only the website shows, so neither those nor the
    # file's layout count as a change. A file that is no JSON is its own text, and a missing one is nil.
    def shown(at)
      return unless @repo.holds?(at, @file)

      text = @repo.show(at, @file)
      data = JSON.parse(text)
      data.is_a?(Hash) ? data.reject { |key, _| key == "website" } : data
    rescue JSON::ParserError
      text
    end
  end
end
