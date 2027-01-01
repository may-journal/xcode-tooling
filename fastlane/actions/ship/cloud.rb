module Ship
  # Nothing tells which commit made a version's build.
  Unknown = Class.new(FastlaneCore::Interface::FastlaneError)

  # What Xcode Cloud built. It is the only uploader, and a build has the number of its run.
  class Cloud
    def initialize(connect, workflow)
      @connect = connect
      @runs = "v1/ciWorkflows/#{workflow}/buildRuns"
    end

    # The builds of a commit by platform, or why they are not there yet. A run that failed stops the lane.
    def builds(release, platforms)
      run = newest_run(release.commit) || (return "Xcode Cloud has no run of #{release.short} yet")
      name = "Xcode Cloud run #{run.dig('attributes', 'number')} of #{release.short}"
      return "#{name} is #{run.dig('attributes', 'executionProgress')}" unless run.dig("attributes", "executionProgress") == "COMPLETE"

      ended = run.dig("attributes", "completionStatus")
      Store::UI.user_error!("#{name} ended #{ended}; run it again in Xcode Cloud, or ship commit:<a later one>") unless ended == "SUCCEEDED"
      sort(name, @connect.builds("v1/ciBuildRuns/#{run['id']}/builds"), release.version, platforms)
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

    # A merge is among the newest runs, so this reads one page alone.
    def newest_run(commit)
      @connect.get("Cloud runs", @runs, { limit: 200, sort: "-number" }).find { |run| commit(run) == commit }
    end

    def commit(run)
      run.dig("attributes", "sourceCommit", "commitSha")
    end

    def made?(run, build)
      @connect.builds("v1/ciBuildRuns/#{run['id']}/builds").any? { |one| one["id"] == build["id"] }
    end

    def sort(name, builds, version, platforms)
      found = builds.to_h { |build| [build["train"]["platform"], build] }
      platforms.each do |platform|
        words = "#{name}: the #{Store::PLATFORMS[platform]} build"
        build = found[platform] || (return "#{words} is not in App Store Connect yet")
        check(words, build, version)
        return "#{words} is PROCESSING" if build.dig("attributes", "processingState") == "PROCESSING"
      end
      found
    end

    def check(words, build, version)
      state, train = build.dig("attributes", "processingState"), build["train"]["version"]
      Store::UI.user_error!("#{words} is #{state}") unless %w[PROCESSING VALID].include?(state)
      return if Gem::Version.new(train) == Gem::Version.new(version)

      Store::UI.user_error!("#{words} is version #{train}, and the release is #{version}")
    end
  end
end
