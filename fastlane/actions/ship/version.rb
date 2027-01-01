module Ship
  # One platform's version of the release on App Store Connect, from opening it to submitting it.
  class Version
    OPEN = "PREPARE_FOR_SUBMISSION".freeze
    RELEASED = %w[READY_FOR_DISTRIBUTION REPLACED_WITH_NEW_VERSION].freeze

    # Someone at Apple or the owner sent these back, so a person decides what happens next.
    RETURNED = %w[DEVELOPER_REJECTED REJECTED METADATA_REJECTED INVALID_BINARY].freeze

    # What a version waits for, where that is the owner.
    OWNER = { "PENDING_DEVELOPER_RELEASE" => "; only the owner can press Release in App Store Connect",
              "WAITING_FOR_EXPORT_COMPLIANCE" => "; only the owner can answer export compliance" }.freeze

    attr_reader :platform, :record

    def initialize(connect, steps, platform, number)
      @connect = connect
      @steps = steps
      @platform = platform
      @number = number
      read
    end

    # Whether the app has ever had a version of this platform.
    def ships?
      !@all.empty?
    end

    def first?
      @all.length == 1
    end

    def label
      "#{Store::PLATFORMS[platform]} #{@number}"
    end

    def state
      record && record.dig("attributes", "appVersionState")
    end

    def released?
      RELEASED.include?(state)
    end

    # Whether its words, pictures and build can still change. A dry run has no version yet.
    def open?
      record.nil? || state == OPEN
    end

    # Whether a submission holds it that nobody has sent yet.
    def joined?
      state == "READY_FOR_REVIEW"
    end

    def status
      "#{label} is #{state || 'not on App Store Connect'}#{OWNER[state]}"
    end

    def check
      check_earlier unless record
      return unless RETURNED.include?(state)

      Store::UI.user_error!("#{label} is #{state}, so this lane leaves it alone. Only the owner can read why in App Store " \
                            "Connect. After a fix, attach its build with store_attach_build and submit there")
    end

    def open
      wanted = { versionString: @number, releaseType: "AFTER_APPROVAL" }
      unless record
        @steps.take("#{label} open") do
          made = create(wanted)
          read
          # Apple can take a moment to list a new version.
          @all << (@record = made) unless record
        end
        return
      end
      done = !open? || record.dig("attributes", "releaseType") == wanted[:releaseType]
      @steps.take("#{label} open, to go live once Apple approves", done: done) { @connect.change("Version", record, wanted) }
    end

    # Hands the version to App Review. A run that stopped halfway left a submission, which this one goes on with.
    def submit
      @steps.take("#{label} submitted for review", done: !open? && !joined?) do
        submission = submissions.first || @connect.write("Submission", :post, "v1/reviewSubmissions", {
          type: "reviewSubmissions", attributes: { platform: platform }, relationships: { app: to("apps", @connect.app.id) }
        })
        add_to(submission)
        wait_until_ready
        @connect.change("Submit #{label}", submission, { submitted: true })
        read
      end
    end

    private

    # Apple opens no version of a platform while an earlier one is on its way to the store.
    def check_earlier
      held = @all.find { |one| ![OPEN, *RELEASED].include?(one.dig("attributes", "appVersionState")) } || return
      state = held.dig("attributes", "appVersionState")
      step = RETURNED.include?(state) ? "only the owner can settle that one in App Store Connect" : "run ship again once Apple has released that one"
      Store::UI.user_error!("#{label} cannot open while #{Store::Listing.label(held)} is #{state}; #{step}")
    end

    def read
      @all = @connect.versions(platform)
      @record = @all.find { |one| Gem::Version.new(one.dig("attributes", "versionString")) == Gem::Version.new(@number) }
    end

    # Apple allows one open version for each platform, so one with another number takes this one.
    def create(wanted)
      held = @all.find { |one| one.dig("attributes", "appVersionState") == OPEN }
      return @connect.change("Version", held, wanted) if held

      @connect.write("Version", :post, "v1/appStoreVersions", {
        type: "appStoreVersions", attributes: wanted.merge(platform: platform),
        relationships: { app: to("apps", @connect.app.id) }
      })
    end

    def submissions
      @connect.all("Submission", "v1/reviewSubmissions", { "filter[app]" => @connect.app.id, "filter[platform]" => platform,
                                                          "filter[state]" => "READY_FOR_REVIEW" })
    end

    def add_to(submission)
      items = @connect.all("Submission", "v1/reviewSubmissions/#{submission['id']}/items", { include: "appStoreVersion" })
      held = items.map { |item| item.dig("relationships", "appStoreVersion", "data", "id") }
      return if held == [record["id"]]

      Store::UI.user_error!("An open submission for #{label} holds something else; only the owner can clear it") unless held.empty?
      @connect.write("Submit #{label}", :post, "v1/reviewSubmissionItems", {
        type: "reviewSubmissionItems", relationships: { reviewSubmission: to("reviewSubmissions", submission["id"]),
                                                        appStoreVersion: to("appStoreVersions", record["id"]) }
      })
    end

    # Apple takes a moment to check a version that joined a submission, and refuses to review it before then.
    def wait_until_ready
      20.times do
        return if read && joined?

        sleep(15)
      end
      Store::UI.user_error!("#{status} five minutes after it joined a submission; run ship again")
    end

    def to(type, id)
      { data: { type: type, id: id } }
    end
  end
end
