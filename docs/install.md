# Install

Download the latest build from the [releases page](https://github.com/jaba0x/SwitchDesk/releases/latest). Every release has a Mac and a Windows download.

=== "macOS"

    With [Homebrew](https://brew.sh), two commands install it and keep it a normal app in Applications:

    ```sh
    brew tap jaba0x/switchdesk https://github.com/jaba0x/SwitchDesk
    brew install --cask switchdesk
    ```

    Homebrew clears the download flag, so SwitchDesk opens straight away. To install by hand instead:

    1. Download `SwitchDesk-…-macos-universal.zip`. It runs natively on both Apple Silicon and Intel Macs.
    2. Unzip it and drag **SwitchDesk** into **Applications**.
    3. The app isn't notarized by Apple, so the first time you open it, right-click it and choose **Open**, then **Open** again in the dialog.

    If macOS says the app is damaged or can't be checked, clear the download flag in Terminal:

    ```sh
    xattr -dr com.apple.quarantine /Applications/SwitchDesk.app
    ```

=== "Windows"

    1. Download `SwitchDesk-…-windows-x64.zip` (Windows 10 or 11, 64-bit).
    2. Unzip it anywhere you like and run `SwitchDesk.exe`.
    3. If SmartScreen warns about an unknown publisher, choose **More info**, then **Run anyway**.

    SwitchDesk uses Microsoft Edge WebView2, which is already part of Windows 10 and 11.

## Updating

From 1.0.27 on, SwitchDesk updates itself. When a newer release is out, it downloads it in the background, checks it against the release's SHA-256 checksums, and says so in the bar at the bottom of the window:

![Update ready in the bottom bar](images/update.png){ .shot }

**Restart** in that bar (or **Restart now** on the card in the corner) puts the new version in place and opens SwitchDesk again. Your switches, credentials and settings stay where they are, since they live in the data folder. After the restart, a card says which version you're on, with a link to what's new.

SwitchDesk checks GitHub when it starts and every six hours after that. Clicking **Up to date** in the bar, or **Settings → Check for updates**, checks right away. With **Download new versions in the background** turned off in Settings, the bar offers the download instead.

The bar shows **Download** instead of **Restart** when SwitchDesk can't replace itself: on macOS when it runs straight from Downloads (move it to Applications), or when it sits in a folder it can't write to. Versions before 1.0.27 show a yellow bar at the top that links to the release page; install the new version the same way as the first one.

!!! note
    The update check was added in version 0.4.0. If you're on an older version, install the latest one once by hand.

## Build it yourself

You need Go 1.26 or newer. On a Mac you also need the Xcode command line tools (`xcode-select --install`).

```sh
git clone https://github.com/jaba0x/SwitchDesk.git
cd SwitchDesk
```

=== "macOS"

    ```sh
    ./scripts/build-mac.sh
    ```

    This builds a universal app, copies it to `/Applications` and opens it. Run it again after `git pull` to update.

=== "Windows"

    ```powershell
    .\scripts\build-windows.ps1
    ```

    The exe ends up in `build\bin\SwitchDesk.exe`.

Both scripts install the [Wails](https://wails.io) command line tool if it's missing and run the tests before building.
