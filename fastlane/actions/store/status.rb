module Store
  # Prints what App Store Connect holds for a listing, and writes nothing. A part that Apple refuses to show is named,
  # and the rest still prints.
  class Status
    # Age rating fields that not every app has to answer.
    OPTIONAL = %w[kidsAgeBand developerAgeRatingInfoUrl gracRatingClassificationNumber ageRatingOverride
                  ageRatingOverrideV2 koreaAgeRatingOverride seventeenPlus].freeze

    def initialize(connect)
      @connect = connect
      @app = "v1/apps/#{connect.app.id}"
    end

    def print
      UI.message("Record #{@connect.app.id}: #{@connect.app.name}")
      shows { info }
      PLATFORMS.each_key { |platform| shows { @connect.versions(platform).each { |version| shows_version(version) } } }
      shows { price }
      shows { purchases }
      shows { newest_build }
      UI.message("App Privacy and agreements: no API reads them; see App Store Connect")
    end

    private

    def shows
      yield
    rescue FastlaneCore::Interface::FastlaneError => e
      UI.important(e.message)
    end

    def info
      infos = @connect.all("App Info", "#{@app}/appInfos")
      infos.each { |one| UI.message("App Info: #{one.dig('attributes', 'state')}") }
      return if infos.empty?

      # An app in the store has two while a version is open, and the lanes write to the open one.
      shown = @connect.edited_info || infos.first
      path = "v1/appInfos/#{shown['id']}"
      @connect.all("Name", "#{path}/appInfoLocalizations").each do |local|
        UI.message("Name (#{local.dig('attributes', 'locale')}): #{local.dig('attributes', 'name')}")
      end
      answers = @connect.get("Age rating", "#{path}/ageRatingDeclaration")["attributes"]
      blank = answers.select { |key, value| value.nil? && !OPTIONAL.include?(key) }.keys.sort
      UI.message("Age rating: #{blank.empty? ? 'every answer set' : "unanswered: #{blank.join(', ')}"}")
    end

    def shows_version(version)
      path = "v1/appStoreVersions/#{version['id']}"
      build = @connect.find("Build", "#{path}/build")
      notes = @connect.find("Review notes", "#{path}/appStoreReviewDetail")
      UI.message("#{Listing.label(version)}: #{version.dig('attributes', 'appVersionState')}")
      UI.message("  Build: #{build ? build.dig('attributes', 'version') : 'none'}")
      UI.message("  Review notes: #{notes && !notes.dig('attributes', 'notes').to_s.empty? ? 'set' : 'blank'}")
    end

    def price
      UI.message("Price: #{@connect.find('Price', "#{@app}/appPriceSchedule") ? 'set' : 'not set'}")
      UI.message("Territories: #{@connect.find('Territories', "#{@app}/appAvailabilityV2") ? 'set' : 'not set'}")
    end

    def purchases
      @connect.all("In-app purchases", "#{@app}/inAppPurchasesV2", { limit: 200 }).each do |purchase|
        UI.message("In-app purchase #{purchase.dig('attributes', 'productId')}: #{purchase.dig('attributes', 'state')}")
      end
    end

    def newest_build
      query = { "filter[app]" => @connect.app.id, sort: "-uploadedDate", limit: 1 }
      build = @connect.get("Builds", "v1/builds", query).first
      return unless build

      uses = { false => "no encryption", true => "uses encryption" }
      UI.message("Build #{build.dig('attributes', 'version')}: export compliance " \
                 "#{uses.fetch(build.dig('attributes', 'usesNonExemptEncryption'), 'unanswered')}")
    end
  end
end
