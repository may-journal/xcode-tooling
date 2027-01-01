require "deliver"
require "fileutils"
require "json"
require "tmpdir"

module Store
  # Sends the listing's pictures with fastlane's own upload, which here never sends a build or submits.
  class Upload
    NEVER = { skip_binary_upload: true, submit_for_review: false, run_precheck_before_submit: false, force: true,
              skip_app_version_update: true }.freeze

    # fastlane's names for Apple's platforms.
    NAMES = { "IOS" => "ios", "MAC_OS" => "osx" }.freeze

    # How many pictures Apple holds in a set.
    MOST = 10

    # The pictures that the App Store shows, by platform and then by set, from a folder with one folder for each size.
    def self.pictures(config, folder)
      sizes = config["sizes"].reject { |size| size["store"] == false }
      sizes.group_by { |size| size["platform"] == "mac" ? "MAC_OS" : "IOS" }.transform_values do |same|
        in_sets(same.flat_map { |size| in_folder(folder, size["folder"]) })
      end
    end

    # Apple puts sizes that are close in one set. fastlane sends the first ten of a set and drops the rest without an
    # error, so more stop the lane before any set is replaced.
    def self.in_sets(files)
      files.group_by { |path| set_of(path) }.each_value do |same|
        next if same.length <= MOST

        UI.user_error!("#{same.map { |path| size_of(path) }.uniq.join(' and ')} put #{same.length} pictures in one set; " \
                       "the App Store shows #{MOST}")
      end
    end

    def self.set_of(path)
      Deliver::AppScreenshot.calculate_display_type(path) ||
        UI.user_error!("#{size_of(path)}/#{File.basename(path)} has a size that the App Store does not take")
    end

    def self.in_folder(folder, size)
      names = Dir.glob("*.{png,jpg}", base: File.join(folder, size))
      UI.user_error!("No #{size} pictures in #{folder}") if names.empty?
      # By number, so 2-map.png comes before 10-list.png.
      names.sort_by { |name| name.gsub(/\d+/) { |digits| format("%09d", digits.to_i) } }.map { |name| File.join(folder, size, name) }
    end

    # The folder that a picture is in.
    def self.size_of(path)
      File.basename(File.dirname(path))
    end

    def initialize(key)
      @key = key
    end

    # Replaces the English pictures of a platform. fastlane sorts a set by file name, so each is named for its place.
    def pictures(platform, by_set)
      Dir.mktmpdir("listing") do |folder|
        locale = File.join(folder, "en-US")
        FileUtils.mkdir_p(locale)
        by_set.each_value do |files|
          files.each.with_index(10) do |file, place|
            FileUtils.cp(file, File.join(locale, "#{place}-#{self.class.size_of(file)}-#{File.basename(file)}"))
          end
        end
        send_up(platform, screenshots_path: folder, skip_metadata: true, overwrite_screenshots: true)
      end
    end

    # The pictures that the screenshots lane left in the app's repo.
    def self.pictures_in_config
      config = JSON.parse(Store.text("screenshots.json"))
      folder = File.expand_path(config["output"], File.dirname(FastlaneCore::FastlaneFolder.path))
      pictures(config, folder)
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
