require "json"
require "open3"
require "time"

module Ship
  # The app's repo: what main holds, the release tag, and the pull request that raises the version.
  class Repo
    MAIN = "origin/main".freeze

    # Where XcodeGen and Xcode keep the version.
    VERSION = /(MARKETING_VERSION\s*[:=]\s*)(["']?)(\d+(?:\.\d+)*)\2/.freeze

    def initialize(root)
      @root = root
      git("fetch", "--quiet", "origin", "main")
    end

    def git(*words)
      run("git", *words).strip
    end

    def show(commit, path)
      run("git", "show", "#{commit}:#{path}")
    end

    def on_main?(commit)
      within?(commit, MAIN)
    end

    def holds?(commit, path)
      !git("ls-tree", "--name-only", commit, "--", path).empty?
    end

    # The commits on main that changed any of these paths, with the newest first. Xcode Cloud builds what main pointed
    # at, so a merge counts and the commits inside it do not.
    def changes(*paths)
      git("log", "--first-parent", "--format=%H", MAIN, "--", *paths).lines(chomp: true)
    end

    # The commits that main has pointed at since one. The wait for a build asks again and again, and can outlast a
    # workflow's GitHub token, so a fetch that fails leaves main as the last one saw it.
    def later(commit)
      said, status = Open3.capture2e("git", "fetch", "--quiet", "origin", "main", chdir: @root)
      Store::UI.important("main could not be read again: #{said.strip}") unless status.success?
      git("rev-list", "--first-parent", "--ancestry-path", "#{commit}..#{MAIN}").lines(chomp: true)
    end

    # Whether a commit comes after another one, with no change at these paths between the two.
    def unchanged?(commit, later, *paths)
      within?(commit, later) && git("diff", "--name-only", commit, later, "--", *paths).empty?
    end

    # The files that set the app's version, with their text.
    def projects(commit)
      files = git("ls-tree", "-r", "--name-only", commit).lines(chomp: true)
      found = files.grep(%r{\A(project\.yml|[^/]+\.xcodeproj/project\.\w+)\z}).to_h { |file| [file, show(commit, file)] }
      found.select { |_, text| text =~ VERSION }
    end

    # Puts the files of a commit in a folder.
    def unpack(commit, folder)
      paths = ["fastlane", Release::FOLDER]
      run("git", "archive", "--output=#{folder}/release.tar", commit, *paths)
      run("tar", "-xf", "#{folder}/release.tar", "-C", folder)
    end

    # Whether two texts are one version, as 1.3 and 1.3.0 are to Apple.
    def self.same?(one, other)
      Gem::Version.new(one) == Gem::Version.new(other)
    end

    # The commit that a release tag names, with or without the v, or nil.
    def tagged(version)
      # A Hash tells 1.3 from 1.3.0, and == does not.
      tags.find { |one, _| one == Gem::Version.new(version) }&.last
    end

    def newest_tag
      tags.keys.max
    end

    def tag(version, commit)
      git("push", "--quiet", "origin", "#{commit}:refs/tags/v#{version}")
    end

    # The next patch version, such as 1.3.1 after 1.3.
    def self.after(version)
      parts = (version.split(".").map(&:to_i) + [0, 0])[0, 3]
      parts[2] += 1
      parts.join(".")
    end

    def raised?(version)
      held = projects(MAIN).values.flat_map { |text| text.scan(VERSION).map { |found| found[2] } }
      held.none? { |one| self.class.same?(one, version) } || pull_request(version)
    end

    # Opens a pull request from GitHub's own API, so GitHub signs its commit.
    def raise_after(version)
      to = self.class.after(version)
      head = git("ls-remote", "origin", "refs/heads/#{branch(version)}").split.first
      unless head
        head = git("rev-parse", MAIN)
        gh("api", "--method", "POST", "repos/{owner}/{repo}/git/refs", "-f", "ref=refs/heads/#{branch(version)}", "-f", "sha=#{head}")
      end
      git("fetch", "--quiet", "origin", head)
      commit_version(head, version, to)
      issue = issue_for(version, to)
      gh("pr", "create", "--base", "main", "--head", branch(version), "--title", "fix(release): raise the version to #{to}",
         "--body", <<~BODY)
           > New builds upload again, as version #{to}.

           ## Background

           Apple released #{version}, so it takes no more builds. The `ship` lane opened this pull request. Closes ##{issue[/\d+\z/]}.

           ## Changelog

           - Fix: the app is version #{to}, since Apple takes no more builds of #{version}.
         BODY
    end

    private

    def within?(commit, later)
      Open3.capture2e("git", "merge-base", "--is-ancestor", commit, later, chdir: @root).last.success?
    end

    # Each release tag's commit by its version. A signed tag has a second line that ends in ^{}, and that is the commit.
    def tags
      @tags ||= git("ls-remote", "--tags", "origin").lines.map(&:split).sort_by(&:last).each_with_object({}) do |(commit, ref), all|
        number = ref[%r{\Arefs/tags/v?(\d+(\.\d+)*)(\^\{\})?\z}, 1]
        all[Gem::Version.new(number)] = commit if number
      end
    end

    # The open issue that the pull request closes. A run that stopped before the pull request left one.
    def issue_for(version, to)
      title = "Raise the version to #{to}"
      held = JSON.parse(gh("issue", "list", "--state", "open", "--limit", "1000", "--json", "title,url"))
      found = held.find { |one| one["title"] == title }
      return found["url"] if found

      gh("issue", "create", "--title", title, "--body",
         "Apple released #{version}, so it takes no more builds. The `ship` lane opened this with its pull request.")
    end

    def branch(version)
      "fix/version-#{self.class.after(version)}"
    end

    # A pull request that somebody closed stays closed.
    def pull_request(version)
      !gh("pr", "list", "--head", branch(version), "--state", "all", "--json", "url", "--jq", ".[].url").empty?
    end

    def commit_version(head, version, to)
      changed = projects(head).transform_values { |text| text.gsub(VERSION) { self.class.same?($3, version) ? "#{$1}#{$2}#{to}#{$2}" : $& } }
      # A run that stopped after this commit leaves a branch with the new version.
      return if changed == projects(head)

      changed.merge!(changelog(head, version, to))
      files = changed.map { |path, text| { path: path, contents: [text].pack("m0") } }
      input = { branch: { repositoryNameWithOwner: gh("repo", "view", "--json", "nameWithOwner", "--jq", ".nameWithOwner"),
                          branchName: branch(version) },
                expectedHeadOid: head, message: { headline: "fix(release): raise the version to #{to}" },
                fileChanges: { additions: files } }
      query = "mutation($input: CreateCommitOnBranchInput!) { createCommitOnBranch(input: $input) { commit { oid } } }"
      gh("api", "graphql", "--input", "-", input: JSON.generate(query: query, variables: { input: input }))
    end

    # An entry for a repo that keeps one file for each.
    def changelog(head, version, to)
      return {} if git("ls-tree", "--name-only", head, "changelog/").empty?

      now = Time.now.utc
      { "changelog/#{now.strftime('%Y-%m-%d-%H%M')}-version-#{to.delete('.')}.md" => <<~ENTRY }
        ### #{now.strftime('%Y.%m.%d.%H%M')}

        > New builds upload again, as version #{to}.

        - Fix: the app is version #{to}.
        - Fix: Apple released #{version}, so it takes no more builds.
        - Fix: what merged since then goes out in #{to}.
      ENTRY
    end

    def gh(*words, input: "")
      run("gh", *words, input: input).strip
    end

    def run(*words, input: "")
      out, said, status = Open3.capture3(*words, stdin_data: input, chdir: @root)
      Store::UI.user_error!("#{words.first(3).join(' ')}: #{said.strip}") unless status.success?
      out.force_encoding("UTF-8")
    end
  end
end
