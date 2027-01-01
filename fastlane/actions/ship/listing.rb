require "digest"

module Ship
  # Sends the words and pictures of a release, and knows when a version already holds them.
  class Listing
    # The files of a language, by what Apple calls them on the version and on the App Info.
    VERSION_WORDS = { "description" => "description", "keywords" => "keywords", "release_notes" => "whatsNew",
                      "support_url" => "supportUrl", "marketing_url" => "marketingUrl",
                      "promotional_text" => "promotionalText" }.freeze
    INFO_WORDS = { "subtitle" => "subtitle", "privacy_url" => "privacyPolicyUrl" }.freeze
    CATEGORIES = { "primary_category" => "primaryCategory", "secondary_category" => "secondaryCategory" }.freeze
    SUBCATEGORIES = { "primary_first_sub_category" => "primarySubcategoryOne",
                      "primary_second_sub_category" => "primarySubcategoryTwo",
                      "secondary_first_sub_category" => "secondarySubcategoryOne",
                      "secondary_second_sub_category" => "secondarySubcategoryTwo" }.freeze

    # words is a folder as fastlane keeps the listing's text. pictures are its files, by platform and size.
    def initialize(connect, steps, key:, words:, pictures:)
      @connect = connect
      @steps = steps
      @upload = Store::Upload.new(key)
      @texts = Store::Listing.new(connect, steps: steps, metadata: words)
      @words = words
      @pictures = pictures
    end

    def send_words(version)
      what = "#{version.label} words"
      return @steps.take(what, done: !version.open?) if version.record.nil? || !version.open?

      @info = @connect.edited_info
      # fastlane's upload stops at a version with no review details, so these go first.
      @texts.review_notes_on(version.record) if file("review_information/notes.txt")
      @steps.take(what, done: words_held?(version)) { @info ? @upload.words(@words, version.platform) : send_own_words(version) }
      # The upload adds a language, and its name can follow only then.
      @texts.name if @info && Dir.exist?(@words) && !Dir.glob("*/name.txt", base: @words).empty?
    end

    def send_pictures(version)
      by_size = @pictures[version.platform]
      return Store::UI.message("#{version.label} pictures: the release shows none, so the last ones stay") unless by_size

      done = !version.open? || (version.record && pictures_held(version) == by_size.values.map { |files| sums(files) }.sort)
      @steps.take("#{version.label} pictures", done: done) { @upload.pictures(version.platform, by_size) }
    end

    private

    def file(name)
      path = File.join(@words, name)
      text = File.exist?(path) ? Store.read(path) : ""
      text.empty? ? nil : text
    end

    def words_held?(version)
      copyright = file("copyright.txt")
      (copyright.nil? || version.record.dig("attributes", "copyright") == copyright) &&
        languages_held?(words_path(version), own_words(version)) && info_held?
    end

    # fastlane's upload always writes to the App Info, so while that is locked the version's own words go without it.
    def send_own_words(version)
      Store::UI.important("The subtitle, the privacy URL and the categories stay, since another platform is in review with them")
      copyright = file("copyright.txt")
      @connect.change("Copyright", version.record, { copyright: copyright }) if copyright
      held = @connect.all("Words", words_path(version)).to_h { |local| [local.dig("attributes", "locale"), local] }
      languages.each do |language|
        texts = texts(language, own_words(version))
        next @connect.change("Words", held[language], texts) if held[language]

        @connect.write("Words", :post, "v1/appStoreVersionLocalizations", {
          type: "appStoreVersionLocalizations", attributes: texts.merge("locale" => language),
          relationships: { appStoreVersion: { data: { type: "appStoreVersions", id: version.record["id"] } } }
        })
      end
    end

    # A first version has nothing new to tell, so Apple takes no release notes on it.
    def own_words(version)
      version.first? ? VERSION_WORDS.reject { |name, _| name == "release_notes" } : VERSION_WORDS
    end

    def words_path(version)
      "v1/appStoreVersions/#{version.record['id']}/appStoreVersionLocalizations"
    end

    # All platforms share the App Info, which is locked once one of them is in review.
    def info_held?
      @info.nil? || (languages_held?("v1/appInfos/#{@info["id"]}/appInfoLocalizations", INFO_WORDS) && categories_held?)
    end

    def languages_held?(path, words)
      held = @connect.all("Words", path).to_h { |local| [local.dig("attributes", "locale"), local["attributes"]] }
      languages.all? { |language| texts(language, words).all? { |attribute, text| held.dig(language, attribute) == text } }
    end

    def languages
      Dir.children(@words).select { |name| Dir.exist?(File.join(@words, name)) } - ["review_information"]
    end

    # What the release says in a language, by Apple's names.
    def texts(language, words)
      words.to_h { |name, attribute| [attribute, file("#{language}/#{name}.txt")] }.compact
    end

    def categories_held?
      apple = Spaceship::ConnectAPI::AppCategory
      holds?(CATEGORIES) { |name| apple.map_category_from_itc(name) } &&
        holds?(SUBCATEGORIES) { |name| apple.map_subcategory_from_itc(name) }
    end

    # Whether the App Info has the category that each file names. The block gives Apple's ID for a name.
    def holds?(categories)
      categories.all? do |name, relation|
        wanted = file("#{name}.txt")
        held = wanted && @connect.find("Category", "v1/appInfos/#{@info['id']}/#{relation}")
        wanted.nil? || (held && held["id"] == yield(wanted))
      end
    end

    # The checksums of the English pictures that a version holds, a list for each size.
    def pictures_held(version)
      local = @connect.all("Pictures", words_path(version)) { |one| one.dig("attributes", "locale") == "en-US" } || (return [])
      sets = @connect.all("Pictures", "v1/appStoreVersionLocalizations/#{local['id']}/appScreenshotSets")
      sets.map do |set|
        @connect.all("Pictures", "v1/appScreenshotSets/#{set['id']}/appScreenshots").map do |picture|
          picture.dig("attributes", "sourceFileChecksum")
        end
      end.reject(&:empty?).sort_by(&:join)
    end

    def sums(files)
      files.map { |path| Digest::MD5.file(path).to_s }
    end
  end
end
