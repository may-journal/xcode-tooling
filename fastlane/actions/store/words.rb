module Store
  # Sends the listing's words to a version, and to the App Info that all platforms share. fastlane's own upload can't: it
  # leaves out the shared words of a new language, deletes the files attached for App Review, and waits for a locked App Info.
  class Words
    # The files of a language, by what Apple calls them on the version and on the App Info.
    VERSION = { "description" => "description", "keywords" => "keywords", "release_notes" => "whatsNew",
                "support_url" => "supportUrl", "marketing_url" => "marketingUrl",
                "promotional_text" => "promotionalText" }.freeze
    INFO = { "subtitle" => "subtitle", "privacy_url" => "privacyPolicyUrl",
             "apple_tv_privacy_policy" => "privacyPolicyText" }.freeze
    CATEGORIES = { "primary_category" => "primaryCategory", "secondary_category" => "secondaryCategory",
                   "primary_first_sub_category" => "primarySubcategoryOne",
                   "primary_second_sub_category" => "primarySubcategoryTwo",
                   "secondary_first_sub_category" => "secondarySubcategoryOne",
                   "secondary_second_sub_category" => "secondarySubcategoryTwo" }.freeze

    # folder keeps the listing's text as fastlane does, with a folder for each language.
    def initialize(connect, steps, folder)
      @connect = connect
      @steps = steps
      @folder = folder
    end

    # An app's first version has nothing new to tell, so Apple takes no release notes on it.
    def send_to(version, first:)
      info = @connect.edited_info
      UI.important("The subtitle, the privacy URL and the categories stay, since another platform is in review with them") unless info
      changes = copyright(version) + languages(version, "appStoreVersion", first ? VERSION.except("release_notes") : VERSION)
      changes += languages(info, "appInfo", INFO) + categories(info) if info
      @steps.take("#{Listing.label(version)} words", done: changes.empty?) { changes.each(&:call) }
    end

    # The text of a file, or nil if there is none.
    def file(name)
      path = File.join(@folder, name)
      text = File.exist?(path) ? Store.read(path) : ""
      text.empty? ? nil : text
    end

    private

    # Each of these gives the calls that would bring App Store Connect to what the files say.
    def copyright(version)
      text = file("copyright.txt")
      return [] if text.nil? || version.dig("attributes", "copyright") == text

      [-> { @connect.change("Copyright", version, { copyright: text }) }]
    end

    def languages(owner, relation, words)
      held = held_by(owner, relation)
      folders = Dir.children(@folder).grep(/\A[a-z]{2,3}(-[A-Za-z]+)?\z/).sort
      folders.filter_map do |language|
        texts = texts(language, words)
        next -> { add(owner, relation, language, texts) } unless held[language]

        changed = texts.reject { |attribute, text| held[language].dig("attributes", attribute) == text }
        -> { @connect.change("Words", held[language], changed) } unless changed.empty?
      end
    end

    def held_by(owner, relation)
      all = @connect.all("Words", "v1/#{owner['type']}/#{owner['id']}/#{relation}Localizations")
      all.to_h { |local| [local.dig("attributes", "locale"), local] }
    end

    # What the files say in a language, by Apple's names. As in fastlane, the default folder fills in for every language.
    def texts(language, words)
      words.to_h { |name, attribute| [attribute, file("#{language}/#{name}.txt") || file("default/#{name}.txt")] }.compact
    end

    # Apple takes a new language of the App Info only with a name. It may add a language to both places at once, so this
    # looks again first.
    def add(owner, relation, language, texts)
      texts = texts.merge(texts(language, { "name" => "name" })) if relation == "appInfo"
      local = held_by(owner, relation)[language]
      return @connect.change("Words", local, texts) if local

      type = "#{relation}Localizations"
      @connect.write("Words", :post, "v1/#{type}", {
        type: type, attributes: texts.merge("locale" => language),
        relationships: { relation => { data: { type: owner["type"], id: owner["id"] } } }
      })
    end

    def categories(info)
      wanted = CATEGORIES.to_h { |name, relation| [relation, category(name)] }.compact
      return [] if wanted.all? { |relation, id| @connect.find("Category", "v1/appInfos/#{info['id']}/#{relation}")&.fetch("id") == id }

      links = wanted.transform_values { |id| { data: { type: "appCategories", id: id } } }
      [-> { @connect.write("Categories", :patch, "v1/appInfos/#{info['id']}", { type: "appInfos", id: info["id"], relationships: links }) }]
    end

    # Apple's ID for the category that a file names, in fastlane's old names or in Apple's.
    def category(name)
      wanted, apple = file("#{name}.txt"), Spaceship::ConnectAPI::AppCategory
      return unless wanted

      name.include?("_sub_") ? apple.map_subcategory_from_itc(wanted) : apple.map_category_from_itc(wanted)
    end
  end
end
