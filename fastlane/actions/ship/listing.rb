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
      @steps.take(what, done: words_held?(version)) { @upload.words(@words, version.platform) }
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
      version_words = version.first? ? VERSION_WORDS.reject { |name, _| name == "release_notes" } : VERSION_WORDS
      copyright = file("copyright.txt")
      (copyright.nil? || version.record.dig("attributes", "copyright") == copyright) &&
        languages_held?("v1/appStoreVersions/#{version.record['id']}/appStoreVersionLocalizations", version_words) &&
        info_held?
    end

    # All platforms share the App Info, which is locked once one of them is in review.
    def info_held?
      @info.nil? || (languages_held?("v1/appInfos/#{@info["id"]}/appInfoLocalizations", INFO_WORDS) && categories_held?)
    end

    def languages_held?(path, words)
      held = @connect.all("Words", path).to_h { |local| [local.dig("attributes", "locale"), local["attributes"]] }
      languages = Dir.children(@words).select { |name| Dir.exist?(File.join(@words, name)) } - ["review_information"]
      languages.all? do |language|
        words.all? do |name, attribute|
          text = file("#{language}/#{name}.txt")
          text.nil? || held.dig(language, attribute) == text
        end
      end
    end

    def categories_held?
      CATEGORIES.all? do |name, relation|
        wanted = file("#{name}.txt")
        held = wanted && @connect.find("Category", "v1/appInfos/#{@info['id']}/#{relation}")
        wanted.nil? || (held && held["id"] == Spaceship::ConnectAPI::AppCategory.map_category_from_itc(wanted))
      end
    end

    # The checksums of the English pictures that a version holds, a list for each size.
    def pictures_held(version)
      path = "v1/appStoreVersions/#{version.record['id']}/appStoreVersionLocalizations"
      local = @connect.all("Pictures", path) { |one| one.dig("attributes", "locale") == "en-US" } || (return [])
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
