cask "voidshell-pi" do
  arch arm: "arm64", intel: "x64"

  version "1.6.1"
  sha256 arm64_linux:  "afde641d6c5904d26960ddb4223bf563b0860cf1a0ebc443b85deff67d048753",
         x86_64_linux: "3c7f00715eb512e165c0da8cad314d73c83b54d5bf7748be4adc618fc8357b68"

  url "https://github.com/earendil-works/pi/releases/download/v#{version}/pi-linux-#{arch}.tar.gz"
  name "Pi"
  desc "Pi coding agent standalone Linux distribution"
  homepage "https://pi.dev/"

  binary "pi/pi"
end
