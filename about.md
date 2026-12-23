---
title: fountain
abstract: |-
  A library and command line program for working with Fountain script/screenplay formatted files.
authors:
  - family_name: Doiel
    given_name: R. S.
    id: https://orcid.org/0000-0003-0900-6903


maintainer:
  - family_name: Doiel
    given_name: R. S.
    id: https://orcid.org/0000-0003-0900-6903

repository_code: https://github.com/rsdoiel/fountain
version: 1.0.6
license_url: https://www.gnu.org/licenses/agpl-3.0.txt

programming_language:
  - Go >= 1.27.5

keywords:
  - GitHub
  - text markup
  - screen play

date_released: 2026-12-23
---

About this software
===================

## fountain 1.0.6

Parser fixes, several of which change how a script is read. The title page ends at a blank line, so opening action is no longer read as part of it, and its values are trimmed. Transitions are recognised. A scene heading needs INT, EXT, EST or I/E, or a forcing dot: a line is no longer a heading because it holds a spaced dash. A speech runs to the next blank line, so the later lines of dialogue are no longer Action. A lone all capitals line is Action. ToYAML returns the document; it returned nothing. New: Element.PlainContent, IsSceneHeading and ShowBoneyard, and fountain2html -boneyard and -dump-css. fountain2html hides boneyard text by default. Go 1.27.5 is the minimum version.

## Authors

- [R. S. Doiel](https://orcid.org/0000-0003-0900-6903)




## Maintainers

- [R. S. Doiel](https://orcid.org/0000-0003-0900-6903)


A library and command line program for working with Fountain script/screenplay formatted files.

- [License](https://www.gnu.org/licenses/agpl-3.0.txt)
- [Code Repository](https://github.com/rsdoiel/fountain)
  - [Issue Tracker](https://github.com/rsdoiel/fountain/issues)

## Programming languages

- Go >= 1.27.5




## Software Requirements

- Go >= 1.27.5


## Software Suggestions

- CMTools >= 0.0.45b
- Pandoc >= 3.9
- GNU Make >= 3


