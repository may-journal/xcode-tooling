require "digest"

module Ship
  # Sends the words and pictures of a release, and knows when a version already holds them.
  class Listing
    # words is a folder as fastlane keeps the listing's text. pictures are its files, by platform and size.
    def initialize(connect, steps, key:, words:, pictures:)
      @connect = connect
      @steps = steps
      @upload = Store::Upload.new(key)
      @texts = Store::Listing.new(connect, steps: steps, metadata: words)
      @words = Store::Words.new(connect, steps, words)
      @has_name = !Dir.glob("*/name.txt", base: words).empty?
      @pictures = pictures
    end

    def send_words(version)
      return @steps.take("#{version.label} words", done: !version.open?) if version.record.nil? || !version.open?

      @texts.review_notes_on(version.record) if @words.file("review_information/notes.txt")
      @words.send_to(version.record, first: version.first?)
      @texts.name if @has_name && @connect.edited_info
    end

    def send_pictures(version)
      by_size = @pictures[version.platform]
      return Store::UI.message("#{version.label} pictures: the release shows none, so the last ones stay") unless by_size

      done = !version.open? || (version.record && pictures_held(version) == by_size.values.map { |files| sums(files) }.sort)
      @steps.take("#{version.label} pictures", done: done) { @upload.pictures(version.platform, by_size) }
    end

    private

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
