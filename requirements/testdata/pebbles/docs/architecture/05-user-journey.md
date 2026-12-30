# User Journey

## Legend

```mermaid
flowchart TB
    persona((1 Persona)):::persona
    screen[2 Screen]:::screen
    action(3 Action):::action

    classDef persona fill:none,stroke:#888
    classDef screen fill:none,stroke:#888
    classDef action fill:none,stroke:#888
```

Numbers match the callout table.

| #   | Description | Why |
| --- | --- | --- |
| 1   | A person | Somebody who writes things down. |
| 2   | A place in the app | Where the guest is. |
| 3   | A thing to do | What the guest does. |

## Journey

```mermaid
flowchart TB
    guest((1 Guest)):::persona
    notes[2 My notes<br/>Req 0101]:::screen
    find(3 Find a note<br/>Req 0102):::action
    look(4 Change how a note looks<br/>Req 0103):::action
    widget[5 The widget<br/>Req 0104]:::screen

    guest --> notes
    guest --> widget
    notes --> find
    find --> notes
    notes --> look

    classDef persona fill:none,stroke:#888
    classDef screen fill:none,stroke:#888
    classDef action fill:none,stroke:#888
```

Numbers match the callout table.

| #   | Description | Type | Why |
| --- | --- | --- | --- |
| 1   | A guest who keeps notes. | Persona | No account. |
| 2   | Every note in one list. | Screen | The newest is first. |
| 3   | Finds a note by a word or its folder. | Action | One word is enough. |
| 4   | Picks the paper. | Action | A note looks like mine. |
| 5   | The newest note on the Home Screen. | Screen | It is there without opening the app. |
