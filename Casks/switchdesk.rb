cask "switchdesk" do
  version "1.0.32"
  sha256 "34f7fe2e7b56a6fa23c171407848302426b12b83c618699a0eece5ac1d51233b"

  url "https://github.com/jaba0x/SwitchDesk/releases/download/v#{version}/SwitchDesk-#{version}-macos-universal.zip"
  name "SwitchDesk"
  desc "Monitor and manage Aruba AOS-CX, AOS-S and Instant On switches over SSH"
  homepage "https://jaba0x.github.io/SwitchDesk/"

  livecheck do
    url :url
    strategy :github_latest
  end

  # SwitchDesk updates itself from the status bar
  auto_updates true

  app "SwitchDesk.app"

  # The app isn't notarized by Apple yet; without this macOS refuses to open it.
  postflight do
    system_command "/usr/bin/xattr",
                   args: ["-dr", "com.apple.quarantine", "#{appdir}/SwitchDesk.app"]
  end

  zap trash: "~/Library/Application Support/SwitchDesk"
end
