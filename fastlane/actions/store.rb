require_relative "store/connect"
require_relative "store/listing"
require_relative "store/status"
require_relative "store/upload"
require_relative "store/words"

module Fastlane
  module Actions
    # Runs one job of the store lanes. fastlane loads this folder with the Fastfile beside it, and only actions fit
    # in it, so this is how a lane reaches the classes in store/.
    class StoreAction < Action
      def self.run(params)
        connect = Store::Connect.new(params[:app])
        listing = Store::Listing.new(connect)
        case params[:job]
        when :status then Store::Status.new(connect).print
        when :attach then listing.attach_newest(params[:platform], params[:build])
        when :name, :age_rating, :review_notes then listing.public_send(params[:job])
        when :words
          words = Store::Words.new(connect, Store::Steps.new, Store.file("metadata"))
          listing.open_versions.each do |platform, version|
            words.send_to(version, first: connect.versions(platform).length == 1)
          end
        when :pictures
          by_platform = Store::Upload.pictures_in_config
          closed = by_platform.keys - listing.open_versions.keys
          # Found out after the first upload, it would leave one platform with new pictures and one with old ones.
          Store::UI.user_error!("No #{closed.map { |one| Store::PLATFORMS[one] }.join(", ")} version is open to edit") unless closed.empty?
          upload = Store::Upload.new(params[:key])
          by_platform.each { |platform, by_size| upload.pictures(platform, by_size) }
        else Store::UI.user_error!("The store action has no job #{params[:job]}")
        end
      end

      def self.description
        "Reads or writes one part of the app's App Store listing"
      end

      def self.available_options
        { job: "Which part, such as status", app: "The app's record", key: "The API key, for an upload",
          platform: "IOS or MAC_OS", build: "A build number" }.map do |name, says|
          FastlaneCore::ConfigItem.new(key: name, description: says, optional: name != :job, sensitive: name == :key,
                                       skip_type_validation: true)
        end
      end

      def self.is_supported?(_platform)
        true
      end
    end
  end
end
