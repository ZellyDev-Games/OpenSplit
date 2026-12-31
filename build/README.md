# OpenSplit desktop builds

Run `task dev` for development or `task build` for a production build.
Wails v3 delegates builds to Task, so the build task invokes the bindings
generator, Vite and the Go compiler directly.

- `bin/` contains the executable and, on macOS, the signed app bundle.
- `windows/` contains the icon, version information and application manifest.
- `darwin/` contains the macOS property lists.

Windows and macOS builds use `wails3 update build-assets` to refresh the
platform files in place from `config.yml`. Edit `info.version` for local
builds. GitHub Actions passes the numeric version from a release tag as
`GIT_TAG` and handles packaging and publishing.

## Mac

The `darwin` directory holds files specific to Mac builds.
These may be customised and used as part of the build. To return these files to the default state, simply delete them
and
build with `wails build`.

The directory contains the following files:

- `Info.plist` - the main plist file used for Mac builds. It is used when building using `wails build`.
- `Info.dev.plist` - same as the main plist file but used when building using `wails dev`.

## Windows

The `windows` directory contains the manifest and rc files used when building with `wails build`.
These may be customised for your application. To return these files to the default state, simply delete them and
build with `wails build`.

- `icon.ico` - The icon used for the application. This is used when building using `wails build`. If you wish to
  use a different icon, simply replace this file with your own. If it is missing, a new `icon.ico` file
  will be created using the `appicon.png` file in the build directory.
- `installer/*` - The files used to create the Windows installer. These are used when building using `wails build`.
- `info.json` - Application details used for Windows builds. The data here will be used by the Windows installer,
  as well as the application itself (right click the exe -> properties -> details)
- `wails.exe.manifest` - The main application manifest file.
