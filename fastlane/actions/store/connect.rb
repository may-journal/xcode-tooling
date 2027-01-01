require "spaceship"

# What the store lanes share. It has names of its own, since an app's Fastfile may define helpers of any name.
module Store
  UI = FastlaneCore::UI

  # Apple's platform names, with the words the lanes print for them.
  PLATFORMS = { "IOS" => "iOS", "MAC_OS" => "macOS" }.freeze

  REFUSALS = [Spaceship::UnexpectedResponse, Spaceship::AccessForbiddenError, Spaceship::UnauthorizedAccessError,
              Spaceship::ProgramLicenseAgreementUpdated].freeze

  # What passes by itself, and the error that it ends a lane with.
  OUTAGES = [Spaceship::InternalServerError, Spaceship::BadGatewayError, Spaceship::GatewayTimeoutError,
             Spaceship::TooManyRequestsError, Spaceship::AppleTimeoutError, Faraday::Error].freeze
  Away = Class.new(FastlaneCore::Interface::FastlaneError)

  # The steps no API can do, by what Apple says when one is missing.
  OWNER_STEPS = {
    /agreement/i => "sign the agreement in App Store Connect, under Business",
    /app ?privacy|data ?usage/i => "publish the App Privacy answers in App Store Connect",
    /NonExemptEncryption|export compliance/i => "answer export compliance for the build in App Store Connect",
    /already (been|being) used/i => "pick a new name, since another account holds this one"
  }.freeze

  # A file of the app's fastlane folder.
  def self.file(name)
    File.join(FastlaneCore::FastlaneFolder.path, name)
  end

  # Ruby takes the encoding from the shell otherwise, and a launchd job or an ssh command has none.
  def self.read(path)
    File.read(path, encoding: "UTF-8").strip
  end

  def self.text(name)
    UI.user_error!("Missing fastlane/#{name}") unless File.exist?(file(name))
    read(file(name))
  end

  # The languages that a folder of listing texts has a folder for, which leaves out default and review_information.
  def self.languages(folder)
    UI.user_error!("No fastlane/metadata folder with the listing's words") unless Dir.exist?(folder)
    Dir.children(folder).grep(/\A[a-z]{2,3}(-[A-Za-z]+)?\z/).sort
  end

  # A text of a language, or nil. As in fastlane, the default folder fills in for every language.
  def self.local(folder, language, name)
    texts = [language, "default"].map { |one| File.join(folder, one, "#{name}.txt") }.select { |path| File.exist?(path) }
    texts.map { |path| read(path) }.find { |text| !text.empty? }
  end

  # Every item of a list. With a block, it is the first item that fits, or nil.
  def self.pages(client, path, params, &fits)
    items = []
    bodies(client, path, params) do |body|
      found = fits && body["data"].find(&fits)
      return found if found

      items.concat(body["data"])
    end
    fits ? nil : items
  end

  # Each page's answer, following the link from one to the next.
  def self.bodies(client, path, params)
    while path
      body = client.get(path, params).body
      yield body
      path = body.dig("links", "next")
      # An empty Hash here would take the place of the page in the link.
      params = nil
    end
  end

  # Makes a call to Apple. A refusal stops the lane in Apple's own words, with the step that only the owner can do.
  def self.heard(what)
    yield
  rescue *OUTAGES => e
    raise Away.new, "#{what}: App Store Connect is not answering (#{e.message.strip}); run the lane again later"
  rescue *REFUSALS => e
    said = e.message.strip.gsub(/\s*\n\s*/, "; ")
    step = OWNER_STEPS.find { |words, _| said =~ words }
    UI.user_error!("#{what}: Apple refused (#{said})#{". Only the owner can #{step.last}" if step}")
  end

  # Takes each step of a lane that is not done yet. A dry run only says which ones it would take.
  class Steps
    def initialize(dry_run: false)
      @dry_run = dry_run
    end

    def take(what, done: false)
      return UI.success("Already done: #{what}") if done
      return UI.important("Would do: #{what}") if @dry_run

      yield
      UI.success("Done: #{what}")
    end
  end

  # Reads and writes one app's record.
  class Connect
    # The states of an App Info that a person can edit, and of one that is or was in the store.
    EDITED = %w[PREPARE_FOR_SUBMISSION DEVELOPER_REJECTED REJECTED].freeze
    OUT = %w[READY_FOR_DISTRIBUTION REPLACED_WITH_NEW_INFO].freeze

    attr_reader :app

    def initialize(app)
      @app = app
      @api = Spaceship::ConnectAPI.tunes_request_client
    end

    def get(what, path, params = nil)
      Store.heard(what) { @api.get(path, params).body["data"] }
    end

    def all(what, path, params = {}, &fits)
      Store.heard(what) { Store.pages(@api, path, params, &fits) }
    end

    # What is there, or nil when Apple says that it does not exist yet.
    def find(what, path)
      Store.heard(what) do
        @api.get(path).body["data"]
      rescue Spaceship::UnexpectedResponse => e
        raise unless e.message =~ /does not exist|no resource/i
      end
    end

    # The builds at a path, each with the version it belongs to. With a block, it is the first one that fits, or nil.
    def builds(path, params = {}, &fits)
      all = []
      Store.heard("Builds") do
        Store.bodies(@api, path, params.merge(include: "preReleaseVersion")) do |body|
          all += with_trains(body)
          break if fits && all.any?(&fits)
        end
      end
      fits ? all.find(&fits) : all
    end

    def write(what, verb, path, data)
      Store.heard(what) do
        answer = @api.public_send(verb, path, { data: data })
        answer && answer.body["data"]
      end
    end

    # Changes some attributes of a record that exists.
    def change(what, record, attributes)
      write(what, :patch, "v1/#{record['type']}/#{record['id']}",
            { type: record["type"], id: record["id"], attributes: attributes })
    end

    def versions(platform)
      all("Versions", "v1/apps/#{app.id}/appStoreVersions", { "filter[platform]" => platform, limit: 50 })
    end

    # The part of the listing that all platforms share, while Apple lets anyone change it.
    def open_info
      edited_info || UI.user_error!("No App Info is open to edit; it opens with the next version")
    end

    # The same, or nil while App Review holds it.
    def edited_info
      infos.find { |state, _| EDITED.include?(state) }&.last
    end

    # The same for a version that is open. Its App Info can come a moment later, and only one in review is a reason to
    # go on without it.
    def info_of_open_version
      10.times do
        state, info = infos.reject { |one, _| OUT.include?(one) }.min_by { |one, _| EDITED.include?(one) ? 0 : 1 }
        return EDITED.include?(state) ? info : nil if state

        sleep(6)
      end
      UI.user_error!("App Store Connect opened a version and no App Info with it; run the lane again")
    end

    private

    # Each App Info after its state.
    def infos
      all("App Info", "v1/apps/#{app.id}/appInfos").map { |info| [info.dig("attributes", "state"), info] }
    end

    def with_trains(body)
      trains = (body["included"] || []).to_h { |train| [train["id"], train["attributes"]] }
      body["data"].map do |build|
        build.merge("train" => trains[build.dig("relationships", "preReleaseVersion", "data", "id")] || {})
      end
    end
  end
end
