# jmail-note

Notes for jmail, a personal messaging service, and later next steps. Both are types of message, which
[`jmail-core`](https://github.com/jarrod-lowe/jmail-core) keeps. A note is text that you write for yourself, and only
somebody with access to your account can see it.

**This repo is little more than one file,** [`manifest.json`](internal/note/manifest.json), which says what a note is: its
words, its icon, and what the form to write one has. Core saves a note by itself, and a client makes the form from the
manifest, so neither has any code for notes. Core's
[TYPE-CONTRACT.md](https://github.com/jarrod-lowe/jmail-core/blob/main/docs/design/architecture/TYPE-CONTRACT.md#types-that-only-save)
explains what each field means.

## How it works

- **A small function, [`register`](handlers/register/), sends the manifest to core each hour.** The same one again changes
  nothing. So if core ever loses it, as when `test` is reset, it is back within an hour.
- **If core doesn't take it, the last good one stays in use.** The function is tried twice more within a few minutes, and
  then an alarm goes to Pushover.
- **After each deployment, [tests](deploy-tests/smoke/) send the manifest too.** So a change counts at once, and the
  deployment fails if core refuses it. They also check that this project may register notes, and no other type.

## Changing the manifest

- **Core has to know a new field or value first.** That takes a release of its
  [`contract`](https://github.com/jarrod-lowe/jmail-core/tree/main/contract), which core itself has deployed, and then its
  new version in [go.mod](go.mod).
- **`audience` can never change,** as core refuses that. So nobody can make old notes public.

## Working on it

- `go test ./...` runs the tests. They need no AWS, as core's own stand-in takes the calls. The tests of a deployment are
  skipped.
- What this project has in AWS is in [rdk/](rdk/). Run `rdk apply` after a change there, and `rdk fetch` first if core's API
  has changed. [rdk-managed/README.md](rdk-managed/README.md) says more.
