require "json"

module Store
  # Writes the parts of a listing that fastlane's own upload leaves out. Each one says so when it is already done.
  class Listing
    # The version states that a person can still edit.
    EDITABLE = %w[PREPARE_FOR_SUBMISSION DEVELOPER_REJECTED REJECTED METADATA_REJECTED INVALID_BINARY].freeze

    CONTACT = { contactFirstName: "first_name", contactLastName: "last_name", contactPhone: "phone_number",
                contactEmail: "email_address" }.freeze

    # What a version is called in every message.
    def self.label(version)
      "#{PLATFORMS[version.dig('attributes', 'platform')]} #{version.dig('attributes', 'versionString')}"
    end

    # metadata is the app's folder of listing texts.
    def initialize(connect, steps: Steps.new, metadata: Store.file("metadata"))
      @connect = connect
      @steps = steps
      @metadata = metadata
    end

    # The name in each language that has one.
    def name
      names = Store.languages(@metadata).to_h { |language| [language, Store.local(@metadata, language, "name")] }.compact
      UI.user_error!("Missing metadata/en-US/name.txt") if names.empty?
      held = @connect.all("Name", "v1/appInfos/#{@connect.open_info['id']}/appInfoLocalizations")
      names.each do |language, wanted|
        local = held.find { |one| one.dig("attributes", "locale") == language }
        @steps.take("name #{wanted} (#{language})", done: local && local.dig("attributes", "name") == wanted) do
          UI.user_error!("App Store Connect has no #{language} listing yet; upload_metadata adds it") unless local
          @connect.change("Name", local, { name: wanted })
        end
      end
    end

    def age_rating
      answers = JSON.parse(Store.text("age_rating.json"))
      held = @connect.get("Age rating", "v1/appInfos/#{@connect.open_info['id']}/ageRatingDeclaration")
      @steps.take("#{answers.length} age rating answers", done: holds?(held, answers)) do
        @connect.change("Age rating", held, answers)
      end
    end

    def review_notes
      open_versions.each_value { |version| review_notes_on(version) }
    end

    # The version of each platform that a person can still edit.
    def open_versions
      versions = PLATFORMS.keys.to_h { |platform| [platform, editable(platform)] }.compact
      UI.user_error!("No version is open to edit") if versions.empty?
      versions
    end

    def review_notes_on(version)
      wanted = review_answers
      held = @connect.find("Review notes", "v1/appStoreVersions/#{version['id']}/appStoreReviewDetail")
      @steps.take("#{self.class.label(version)} review notes", done: held && holds?(held, wanted)) do
        next @connect.change("Review notes", held, wanted) if held

        @connect.write("Review notes", :post, "v1/appStoreReviewDetails", {
          type: "appStoreReviewDetails", attributes: wanted,
          relationships: { appStoreVersion: { data: { type: "appStoreVersions", id: version["id"] } } }
        })
      end
    end

    def attach_newest(platform, number)
      platform = (platform || "IOS").to_s
      UI.user_error!("platform: is one of #{PLATFORMS.keys.join(', ')}") unless PLATFORMS.key?(platform)
      version = editable(platform) || UI.user_error!("No #{PLATFORMS[platform]} version is open to edit")
      build = valid_build(version, number) ||
              UI.user_error!("App Store Connect has no valid build#{" #{number}" if number} of #{self.class.label(version)}")
      attach(version, build)
    end

    # Puts a build on a version, then reads it back, so nothing goes to review with another one.
    def attach(version, build)
      what = "#{self.class.label(version)} build #{build.dig('attributes', 'version')}"
      @steps.take(what, done: build_on(version) == build["id"]) do
        @connect.write(what, :patch, "v1/appStoreVersions/#{version['id']}/relationships/build",
                       { type: "builds", id: build["id"] })
        UI.user_error!("#{what} does not read back") unless build_on(version) == build["id"]
      end
    end

    private

    def build_on(version)
      build = @connect.find("Build", "v1/appStoreVersions/#{version['id']}/build")
      build && build["id"]
    end

    def text(name)
      path = File.join(@metadata, name)
      UI.user_error!("Missing metadata/#{name}") unless File.exist?(path)
      Store.read(path)
    end

    def holds?(record, attributes)
      attributes.all? { |key, value| record["attributes"][key.to_s] == value }
    end

    def editable(platform)
      @connect.versions(platform).find { |version| EDITABLE.include?(version.dig("attributes", "appVersionState")) }
    end

    # The newest valid build of a version. Apple may hold 1.0 as 1 or 1.0.0, so Gem::Version compares them.
    def valid_build(version, number)
      query = { "filter[app]" => @connect.app.id, "filter[processingState]" => "VALID", "filter[expired]" => "false",
                "filter[preReleaseVersion.platform]" => version.dig("attributes", "platform"),
                sort: "-uploadedDate", limit: 200 }
      query["filter[version]"] = number.to_s if number
      @connect.builds("v1/builds", query) do |build|
        train = build["train"]["version"]
        train && Gem::Version.new(train) == Gem::Version.new(version.dig("attributes", "versionString"))
      end
    end

    # Apple asks for the owner's review contact with the notes. Each part that the app has a file of goes along.
    def review_answers
      parts = CONTACT.select { |_, file| File.exist?(File.join(@metadata, "review_information", "#{file}.txt")) }
      parts.transform_values { |file| text("review_information/#{file}.txt") }
           .merge(notes: text("review_information/notes.txt"), demoAccountRequired: false)
    end
  end
end
