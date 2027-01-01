# Containers

```mermaid
C4Container
    title xcode-tooling

    Person(owner, "1 Owner")
    System_Boundary(own, "This repo") {
        Container(checks, "6 Repo checks", "Go", "fitness/*")
        Container(journey, "7 Journey map", "Go", "cmd/journey")
        Container(capture, "8 Named captures", "Go", "cmd/capture")
    }

    System_Ext(fastlaneRun, "2 An app's fastlane run", "Its lane file imports the shared lanes at the tag it names")
    System_Ext(cloudRun, "3 An app's Xcode Cloud run", "Its shim clones the tag it names and runs the cloud scripts")
    System_Ext(asc, "4 App Store Connect API", "REST")
    System_Ext(xcodegen, "5 XcodeGen 2.46.0", "Release zip")

    Rel(owner, fastlaneRun, "A")
    Rel(fastlaneRun, asc, "B")
    Rel(fastlaneRun, xcodegen, "C")
    Rel(cloudRun, xcodegen, "D")
    Rel(owner, checks, "E")
    Rel(owner, journey, "F")
    Rel(owner, capture, "G")

    UpdateElementStyle(owner, $bgColor="#334155", $borderColor="#1e293b", $fontColor="#ffffff")
    UpdateElementStyle(checks, $bgColor="#0f766e", $borderColor="#115e59", $fontColor="#ffffff")
    UpdateElementStyle(journey, $bgColor="#0f766e", $borderColor="#115e59", $fontColor="#ffffff")
    UpdateElementStyle(capture, $bgColor="#0f766e", $borderColor="#115e59", $fontColor="#ffffff")
    UpdateElementStyle(fastlaneRun, $bgColor="#64748b", $borderColor="#475569", $fontColor="#ffffff")
    UpdateElementStyle(cloudRun, $bgColor="#64748b", $borderColor="#475569", $fontColor="#ffffff")
    UpdateElementStyle(asc, $bgColor="#64748b", $borderColor="#475569", $fontColor="#ffffff")
    UpdateElementStyle(xcodegen, $bgColor="#64748b", $borderColor="#475569", $fontColor="#ffffff")
```

```mermaid
C4Container
    title Legend

    Person(actor, "Person", "Owner who runs a lane")
    System_Boundary(inside, "System boundary") {
        Container(built, "Container", "Tech", "Program this repo builds")
    }
    System_Ext(outside, "External", "App file or API that calls in or is called")

    UpdateElementStyle(actor, $bgColor="#334155", $borderColor="#1e293b", $fontColor="#ffffff")
    UpdateElementStyle(built, $bgColor="#0f766e", $borderColor="#115e59", $fontColor="#ffffff")
    UpdateElementStyle(outside, $bgColor="#64748b", $borderColor="#475569", $fontColor="#ffffff")
```

Numbers on nodes and letters on arrows match the callout table. The scripts and lanes run inside each app's runs, from the tag the app names, `v1` today. This repo's own checks are programs that only its commits run. [03-components.md](03-components.md) shows their files.

| #   | Description | Why |
| --- | --- | --- |
| 1   | Same actor as the system context. | Runs lanes on a Mac. |
| 2   | `fastlane` in an app, on a Mac, with the shared lanes imported. | A Mac runs what the cloud runs. |
| 3   | Xcode Cloud building an app, whose shim fetches the cloud scripts. | Each app runs the release its tag points at when the run starts. |
| 4   | Builds, tester groups and Xcode Cloud runs. | The team's API key signs each call. |
| 5   | The XcodeGen release the post-clone script downloads. | One generator version for every app. |
| 6   | This repo's own checks in `fitness/`, each a Go program that Fitness Runner builds. | A rule fails a commit before anyone reviews it. |
| 7   | `cmd/journey`, which writes a map of an app's screens. | `go run` compiles and keeps the release an app names, so no release holds a binary. |
| 8   | `cmd/capture`, which takes a picture of each moment that the app's tests name. | It embeds the capture scripts, so an app needs no clone of them. |
| A   | Runs `fastlane archive` or a status lane. | A Mac proves a build without uploading it. |
| B   | The shared lanes read builds and groups, start a run on main, send the App Store listing and submit a release. | Nothing here uploads a build. |
| C   | `archive` runs the post-clone script, which fetches XcodeGen. | Local and cloud projects match. |
| D   | The post-clone script fetches XcodeGen unless that version is installed. | A fresh cloud machine has none. |
| E   | A commit runs every check. | The web pages here meet one standard. |
| F   | Runs `journey open`, `journey build` or `journey check` from the app's Makefile. | The app's requirement docs name its screens. |
| G   | Runs `capture all`, `capture release` over a release file, or `capture tag` for a past release. | One run of the tests gives every picture. |
