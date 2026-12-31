require "fileutils"
require "json"
require "tmpdir"

module Store
  # Sends the listing's words and pictures with fastlane's own upload, which here never sends a build or submits.
  class Upload
    NEVER = { skip_binary_upload: true, submit_for_review: false, run_precheck_before_submit: false, force: true,
              skip_app_version_update: true, automatic_release: true }.freeze

    # fastlane's names for Apple's platforms.
    NAMES = { "IOS" => "ios", "MAC_OS" => "osx" }.freeze

    # The pictures of each size that the App Store shows, by platform, from a folder with one folder for each size.
    def self.pictures(config, folder)
      sizes = config["sizes"].reject { |size| size["store"] == false }
      sizes.group_by { |size| size["platform"] == "mac" ? "MAC_OS" : "IOS" }.transform_values do |same|
        same.to_h { |size| [size["folder"], in_folder(folder, size["folder"])] }
      end
    end

    # Apple holds ten in a set, so more stop the lane before any set is replaced.
    def self.in_folder(folder, size)
      files = Dir.glob("*.{png,jpg}", base: File.join(folder, size)).sort.map { |name| File.join(folder, size, name) }
      UI.user_error!("No #{size} pictures in #{folder}") if files.empty?
      UI.user_error!("#{size} has #{files.length} pictures; the App Store shows 10") if files.length > 10
      files
    end

    def initialize(key)
      @key = key
    end

    # The name and the review notes have lanes of their own, so they stay out.
    def words(metadata, platform)
      Dir.mktmpdir("listing") do |folder|
        FileUtils.cp_r(File.join(metadata, "."), folder)
        FileUtils.rm_rf(Dir[File.join(folder, "*", "name.txt")] << File.join(folder, "review_information"))
        send_up(platform, metadata_path: folder, skip_screenshots: true)
      end
    end

    # Replaces the English pictures of a platform. fastlane sorts a set by file name, so each is named for its size.
    def pictures(platform, by_size)
      Dir.mktmpdir("listing") do |folder|
        locale = File.join(folder, "en-US")
        FileUtils.mkdir_p(locale)
        by_size.each do |size, files|
          files.each { |file| FileUtils.cp(file, File.join(locale, "#{size}-#{File.basename(file)}")) }
        end
        send_up(platform, screenshots_path: folder, skip_metadata: true, overwrite_screenshots: true)
      end
    end

    # The pictures that the screenshots lane left in the app's repo.
    def pictures_in_config
      config = JSON.parse(Store.text("screenshots.json"))
      folder = File.expand_path(config["output"], File.dirname(FastlaneCore::FastlaneFolder.path))
      self.class.pictures(config, folder).each { |platform, by_size| pictures(platform, by_size) }
    end

    private

    def send_up(platform, **what)
      Store.heard("Listing for #{PLATFORMS[platform]}") do
        Fastlane::Actions::StoreAction.other_action.upload_to_app_store(
          **NEVER, **what, api_key: @key, platform: NAMES.fetch(platform)
        )
      end
    end
  end
end
