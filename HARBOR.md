# Harbor

Harbor is a personal fork of [HolyArrs](https://github.com/HolyArrs/HolyArrs),
the one-app replacement for Sonarr, Radarr, Lidarr, Prowlarr, Bazarr and Seerr.
All credit for the original app goes to the HolyArrs project and its author.

Harbor keeps everything HolyArrs does and adds, over time:

- seven places in a slim side bar (Home, Find, Requests, Downloads, Library,
  Tower, Settings) with a second menu that names every page of the place you
  are in, and one find box for titles, pages and settings
- books, audiobooks and comics
- single-song and Soulseek music requests
- trailer files, an inspection step before a file lands, undo, a space planner
- a direct link to the Glowfin streaming app

## The name people see is Angler

Since December 2026 every page calls the app Angler, with its own mark
(tools/angler-brand makes every logo file). The container, the image, the
address, stored names and file names keep "harbor", so installs, links and
Glowfin's connection carry on unchanged. In code and in this file it is still
Harbor.

## Licence

Harbor is released under the same licence as HolyArrs, the
[GNU AGPL-3.0](LICENSE). The source of every change is in this repository.
This file and the note at the top of the README are the notice that this
version has been changed from the original, starting 20 November 2026.

Harbor is not affiliated with or supported by the HolyArrs project. Please do
not ask the HolyArrs author for help with Harbor.

## How HolyArrs updates reach Harbor

Once a week the newest HolyArrs code is merged into Harbor. To keep those
merges clean, Harbor follows three rules:

1. **New things go in new files.** Harbor's pages, modules and workflows live
   in their own files and folders (named `harbor` where a name is needed).
2. **HolyArrs files are changed as little as possible.** When one must change,
   the change is kept to a few lines that hook in the Harbor code.
3. **Removed on purpose.** These HolyArrs files are deleted here and stay
   deleted when an update touches them: `.github/workflows/cla.yml`,
   `.github/workflows/scorecard.yml`, `.github/CODEOWNERS`,
   `.github/workflows/desk.yml` and the `.github/desk/` folder (the HolyArrs
   issue bot; it needs HolyArrs's own bot key). They only make sense in the
   original repository.

The HolyArrs release workflows (`release.yml`, `sign.yml`, `linux.yml`,
`synology.yml`) are left untouched and unused. They only start from a version
tag, and Harbor does not push version tags.

4. **No self-updates.** HolyArrs 1.3 can download and run a newer HolyArrs
   by itself. Harbor's image is built with the `noupdater` tag and the
   install sets `HOLYARRS_UPDATE_CHECK=off`, so Harbor is never swapped for
   plain HolyArrs; Harbor updates come from its own image (Tower checks
   hourly).

## English only

HolyArrs keeps every word in language files and its tests fail on English typed
into a page. Harbor's own words are typed straight in, so that test leaves out
`lib/harbor` and allows each shared page the number of lines Harbor put there
(`app/frontend/src/lib/harbor/english-pages.json`). Every other page is still
checked. When Harbor adds or removes words in a shared page, change its number.

## Builds

`.github/workflows/harbor-image.yml` checks every pull request (image build,
`go build`, `go vet`) and builds every change on `main` into
`ghcr.io/thebenpsych/harbor:latest`. Nothing is published to Docker Hub.

## Install on Tower

`deploy/harbor/harbor-install.sh` installs Harbor on the Unraid server next to
the old apps. Paste this into the Unraid terminal (the `>_` icon, top right):

```sh
true; curl -fsSL https://raw.githubusercontent.com/TheBenPsych/HolyArrs/main/deploy/harbor/harbor-install.sh | bash ; true
```

It starts the container `harbor` on port 6262, gives it the media folder
read-only (watch-only mode, for the practice week) and hands Harbor the
addresses and keys of Radarr, Sonarr, Lidarr, Prowlarr, Bazarr and Seerr, so
**Settings > Import from other apps** can read them without typing. It only
looks at the old apps and never changes them. Running it again updates Harbor
and keeps its settings. `HARBOR_DRY=1` before `bash` shows what it would do
and changes nothing; `HARBOR_MODE=full` makes the media folder writable, for
the switch-over. Running it again keeps the mode Harbor already has.

When the video shrinker (Tdarr, set up by Glowfin's `setup-tdarr.sh`) is on
Tower, the install also gives Harbor Tdarr's folder read-only at `/tdarr`
(with one writable folder of its own, `/tdarr/harbor`) and the originals
folder read-only at `/tdarr-backup`. That is what **Tower > Shrinker** reads
(`app/backend/internal/health/harbor_shrinker.go`). Harbor only leaves notes
in `/tdarr/harbor` (settings, Put back, Fix it, Skip tonight); Tower's helper
(`tdarr-watch.sh harbor`, every 2 minutes) does the work. Harbor never talks
to Tdarr and never changes a video.

## FlareSolverr

When Tower runs FlareSolverr (for Prowlarr), the install finds it and passes
its address as `HARBOR_FLARESOLVERR`. HolyArrs 1.3.4 and newer open a site's
bot check through a bot-check plugin; when no such plugin is installed,
Harbor serves as that solver and asks Tower's FlareSolverr, only when a site
shows its check (`app/backend/internal/sources/harbor_flaresolverr.go`,
hooked in with one line in `app/backend/cmd/holyarrs/plugin_hooks_wiring.go`).
The early per-Source FlareSolverr address (HolyArrs change #668, never
shipped by HolyArrs) is gone.

## Database steps

Harbor adds no numbered migrations of its own: HolyArrs owns the numbers in
`app/backend/internal/core/database/migrations/main`, and a Harbor step
would clash with a later HolyArrs one. An early Harbor step,
`0160_source_flaresolverr.sql`, did clash; `harbor_migrations.go` (one hook
line in `store.go`) drops its row so HolyArrs's own 160 onward run.

## Drop folder

The install makes `Media/Drop` on Tower and gives it to Harbor as
`HARBOR_DROP_DIR=/data/Drop`. Every 5 minutes Harbor looks through it with
the other watched folders (`app/backend/internal/importer/harbor_drop.go`,
hooked into `ReadWatchFolders`): a movie or episode file whose title is on
the shelves and still needs that file is named and moved to its place.
Anything unsure stays there for Import files by hand. In watch-only mode
the drop folder waits, because Harbor places no files then.

## Manga engine trial

`deploy/harbor/harbor-manga-trial.sh` starts Suwayomi (the community manga
engine Harbor's Manga lane will drive, build step 9) by itself on Tower, on
port 4567, so it can be tried before anything is built on top of it. It adds
no manga sources and touches nothing else. Paste into the Unraid terminal:

```sh
true; curl -fsSL https://raw.githubusercontent.com/TheBenPsych/HolyArrs/main/deploy/harbor/harbor-manga-trial.sh | bash ; true
```

Remove it again (settings and downloaded manga stay on disk):

```sh
true; docker rm -f harbor-manga-engine ; true
```
