# Contributing documentation

**Audience**: Anyone who would like to contribute to the MapleAI Fabric documentation.

This short guide describes how the MapleAI Fabric documentation is structured,
built and published, as well as a few conventions that help writers make changes
to it. The toolchain and most content are inherited from the upstream
Hyperledger Fabric documentation project, so some steps refer to upstream
infrastructure; where a step applies to this distribution, the MapleAI
repository is named instead.

In this topic, we're going to cover:
* [An introduction to the documentation](#introduction)
* [Repository folder structure](#repository-folders)
* [International language folder structure](#international-folders)
* [Making documentation changes](#making-changes)
* [Building the documentation on your local machine](#building-locally)
* [Building the documentation on GitHub with ReadTheDocs](#building-on-github)
* [Getting your change approved](#making-a-pr)
* [Making a change to Commands Reference](#commands-reference-updates)
* [Adding a new CLI command](#adding-a-new-cli-command)

## Introduction

The MapleAI Fabric documentation is written in a combination of
[Markdown](https://www.markdownguide.org/) and
[reStructuredText](http://docutils.sourceforge.net/rst.html) source files. As a
new author you can use either format. We recommend that you use Markdown as an
easy and powerful way to get started. If you have a background in Python, you
may prefer to use rST.

During the documentation build process, the documentation source files are
converted to HTML using [Sphinx](http://www.sphinx-doc.org/en/stable/). The
generated HTML files for this distribution are built from this repository. The
upstream Hyperledger Fabric documentation is published on its [public
documentation website](http://hyperledger-fabric.readthedocs.io), where users can
select different languages and versions.

The upstream documentation organizes its published versions like this, for
example:

  * [Latest version of US English](https://hyperledger-fabric.readthedocs.io/en/{BRANCH_DOC}/)
  * [Latest version of Chinese](https://hyperledger-fabric.readthedocs.io/zh_CN/{BRANCH_DOC}/)
  * [Version 2.2 of US English](https://hyperledger-fabric.readthedocs.io/en/release-2.2/)
  * [Version 1.4 of US English](https://hyperledger-fabric.readthedocs.io/en/release-1.4/)

The English source files for this distribution live in this repository
([`mapleaiorg/fabric`](https://github.com/mapleaiorg/fabric/)). International
language source files are maintained upstream in a single [Fabric i18n
repository](https://github.com/hyperledger/fabric-docs-i18n). Different versions
of the upstream documentation are held within the appropriate GitHub release
branch.

## Repository folders

This repository and the upstream international language repository have
essentially the same structure, so let's start by examining the English source
files for this distribution.

All files relating to documentation reside within the `docs/` folder:

```bash
docs
├── custom_theme
├── source
│   ├── _static
│   ├── _templates
│   ├── commands
│   ├── create_channel
│   ├── deployorderer
│   ├── deploypeer
│   ├── dev-setup
│   ├── diagrams
│   ...
│   ├── orderer
│   ├── peers
│   ├── policies
│   ├── private-data
│   ├── smartcontract
│   ├── style-guides
│   └── tutorial
└── wrappers
```

The most important folder is `source/` because it holds the source language
files. The documentation build process uses the `make` command to convert these
source files to HTML, which are stored in the dynamically created `build/html/`
folder:

```bash
docs
├── build
│   ├── html
├── custom_theme
├── source
│   ├── _static
│   ├── _templates
│   ├── commands
│   ├── create_channel
│   ├── deployorderer
│   ├── deploypeer
│   ├── dev-setup
│   ├── diagrams
    ...
```

Spend a little time navigating the [docs
folder](https://github.com/mapleaiorg/fabric/tree/main/docs) in this repository.
Click on the following links to see how different source files map to their
corresponding published topics. The equivalent published pages linked here are
rendered by the upstream Hyperledger Fabric documentation site.

* [`/docs/source/index.rst`](https://raw.githubusercontent.com/mapleaiorg/fabric/main/docs/source/index.rst) maps to the documentation title page (equivalent upstream page: [Hyperledger Fabric title page](https://hyperledger-fabric.readthedocs.io/en/{RTD_TAG}/))

* [`/docs/source/peers/peers.md`](https://raw.githubusercontent.com/mapleaiorg/fabric/main/docs/source/peers/peers.md)
  maps to the Peers topic (equivalent upstream page:
  [Peers](https://hyperledger-fabric.readthedocs.io/en/{RTD_TAG}/peers/peers.html))

We'll see how to make changes to these files a little later.

## International folders
The upstream international language repository,
[`fabric-docs-i18n`](https://github.com/hyperledger/fabric-docs-i18n), follows
almost exactly the same structure as this repository, which holds the English
source files for this distribution.  The difference is that each language is located within its own
folder within `docs/locale/`:

```bash
fabric-docs-i18n/docs
└── locale
    ├── ja_JP
    ├── ml_IN
    ├── pt_BR
    └── zh_CN
```
Examining any one of these folders shows a familiar structure:
```bash
locale/ml_IN
├── custom_theme
├── source
│   ├── _static
│   ├── _templates
│   ├── commands
│   ├── create_channel
│   ├── deployorderer
│   ├── deploypeer
│   ├── dev-setup
│   ├── diagrams
│   ...
│   ├── orderer
│   ├── peers
│   ├── policies
│   ├── private-data
│   ├── smartcontract
│   ├── style-guides
│   └── tutorial
└── wrappers
```

As we'll soon see, the similarity of the international language and English
folder structures means that the same instructions and commands can be used to
manage different language translations.

Again, spend some time examining the [international language
repository](https://github.com/hyperledger/fabric-docs-i18n).

## Making changes

To update the documentation, you simply change one or more language source files
in a local git feature branch, build the changes locally to check they're OK,
and submit a Pull request (PR) to merge your branch into the appropriate
repository branch. Once your PR has been reviewed and approved by the appropriate
maintainers for the language, it will be merged into the repository and become
part of the published documentation. It really is that easy!

As well as being polite, it's a really good idea to test any documentation
changes before you request to include them in a repository. The following sections
show you how to:

* Build and review a documentation change on your own machine.


* Push these changes to your GitHub repository fork where they can populate your
  personal [ReadTheDocs](https://readthedocs.org/) publication website for
  collaborators to review.


* Submit your documentation PR for inclusion in this repository (or the
  upstream `fabric-docs-i18n` repository for translations).

## Building locally

Use these simple steps to build the documentation.

1. Create a fork of this
[`mapleaiorg/fabric`](https://github.com/mapleaiorg/fabric) repository (or the
upstream [`fabric-docs-i18n`](https://github.com/hyperledger/fabric-docs-i18n)
repository for translations) to your GitHub account.

2. Install the following prerequisites; you may need to adjust depending on your
   OS:

   * [Docker](https://docs.docker.com/get-docker/)

3. For English documentation:
   ```bash
   git clone git@github.com:mapleaiorg/fabric.git
   cd fabric
   make docs
   ```

   For International Languages (Malayalam as an example):
   ```bash
   git clone git@github.com:hyperledger/fabric-docs-i18n.git
   cd fabric-docs-i18n
   make docs-lang-ml_IN
   ```

   The `make` command generates documentation html files in the `docs/build/html/`
   folder which you can now view locally; simply navigate your browser to the
   `docs/build/html/index.html` file. For International Languages, you need to read `docs/build/html/` as
   `docs/locale/${LANG_CODE}/_build/html/` (e.g., `docs/locale/ml_IN/_build/html/`).

4. Now make a small change to a file, and rebuild the documentation to verify
   that your change was as expected. Every time you make a change to the
   documentation you will of course need to rerun `make docs`.

5. If you'd like, you may also run a local web server with the following
   commands (or equivalent depending on your OS):

   ```bash
   sudo apt-get install apache2
   cd docs/build/html
   sudo cp -r * /var/www/html/
   ```

   You can then access the html files at `http://localhost/index.html`.

6. You can learn how to make a PR [here](./github/github.html). Moreover, if you
   are new to git or GitHub, you will find the [Git
   book](https://git-scm.com/book/en/v2) invaluable.

## Building on GitHub

It is often helpful to use your fork of this repository to build the
documentation so that others can review your changes before you submit them for
approval. The following instructions show you how to use ReadTheDocs to
do this.

1. Go to [`http://readthedocs.org`](http://readthedocs.org) and sign up for an
   account. Choose the "sign up with GitHub" option.
2. Fork the [`mapleaiorg/fabric`](https://github.com/mapleaiorg/fabric) repository.
3. Import a project. Select your fork of the mapleaiorg/fabric repository. You will need to
   create a unique name for the project, such as YOUR_USERNAME-fabric.
4. Check in the `Admin`, `Integrations` settings to verify you have one `GitHub
   incoming webhook`.
5. From your fork, go to `Settings` in the upper right portion of the screen.
6. Click `Webhooks`.
7. Find your new webhook. It will begin with
  `https://readthedocs.org/api/v2/webhook/YOUR_PROJECT_NAME`
8. Scroll to the `Which events would you like to trigger this webhook?` setting
   and unselect `Pull requests`.
9. Click `Update webhook`.

Use the upstream `fabric-docs-i18n` repository instead of `mapleaiorg/fabric`
in the above instructions if you're building an international language
translation.

Now, anytime you modify or add documentation content to your fork, this URL will
automatically get updated with your changes!

## Making a PR

You can submit your PR for inclusion using the following
[instructions](./github/github.html).

Pay special attention to signing your commit with the `-s` option:

```bash
git commit -s -m "My Doc change"
```

This states that your changes conform to the [Developer Certificate of
Origin](https://en.wikipedia.org/wiki/Developer_Certificate_of_Origin).

Before your PR can be included in this repository (or the upstream
`fabric-docs-i18n` repository), it must be approved by an appropriate
maintainer. For example, a Japanese translation must be approved by a Japanese
maintainer, and so on. For this distribution, see the MapleAI maintainers in
[`MAINTAINERS.md`](https://github.com/mapleaiorg/fabric/blob/main/MAINTAINERS.md)
and the repository
[`CODEOWNERS`](https://github.com/mapleaiorg/fabric/blob/main/CODEOWNERS) file.
Upstream documentation maintainers are listed in the
[`fabric-docs-i18n` CODEOWNERS](https://github.com/hyperledger/fabric-docs-i18n/blob/main/CODEOWNERS)
file.

The upstream language repositories have a GitHub webhook defined so that, once
approved, newly merged content in the `docs/` folder triggers an automatic build
and publication of the updated documentation.

**Note:** Documentation maintainers are not able to merge documentation PRs by clicking the `Merge pull request` button. Instead, if you are a documentation maintainer and have approved the PR, simply add the label `doc-merge` to the PR and a `Mergify` bot that runs every minute will merge the PR.


## Commands Reference updates

Updating content in the Commands Reference topic requires additional steps. (The
upstream Hyperledger Fabric rendering of that topic is at [Commands
Reference](https://hyperledger-fabric.readthedocs.io/en/{BRANCH_DOC}/command_ref.html).) Because the information in the Commands
Reference topic is generated content, you cannot simply update the associated
markdown files.
- Instead you need to update the `_preamble.md` or `_postscript.md` files under
  `docs/wrappers` for the command.
- To update the command help text, you need to edit the associated `.go` file
  for the command that is located under `internal/peer`.
- Then, from the repository root, you need to run the command `make help-docs`
  which generates the updated markdown files under `docs/source/commands`.

Remember that when you push the changes to GitHub, you need to include the
`_preamble.md`, `_postscript.md` or `_.go` file that was modified as well as the
generated markdown file.

This process only applies to English language translations. Command Reference
translation is currently not possible in international languages.

## Adding a new CLI command

To add a new CLI command, perform the following steps:

- Create a new folder under `internal/peer` for the new command and the
  associated help text. See `internal/peer/version` for a simple example to get
  started.
- Add a section for your CLI command in `scripts/help_docs.sh`.
- Create two new files under `docs/wrappers` with the associated content:
  - `<command>_preamble.md` (Command name and syntax)
  - `<command>_postscript.md` (Example usage)
- Run `make help-docs` to generate the markdown content and push all of the
  changed files to GitHub.

This process only applies to English language translations. CLI
command translation is currently not possible in international languages.

<!--- Licensed under Creative Commons Attribution 4.0 International License
https://creativecommons.org/licenses/by/4.0/ -->
