#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 2 || ! "$1" =~ ^v[0-9]+\.[0-9]+\.[0-9]+([-+][0-9A-Za-z.-]+)?$ || ! "$2" =~ ^[a-f0-9]{64}$ ]]; then
  echo "Usage: $0 <vMAJOR.MINOR.PATCH> <darwin_all archive SHA-256>" >&2
  exit 1
fi

cat <<EOF
class Simtool < Formula
  desc "Browse iOS simulators and Android emulators, apps, and files"
  homepage "https://github.com/azizuysal/simtool"
  url "https://github.com/azizuysal/simtool/releases/download/$1/simtool_${1#v}_darwin_all.tar.gz"
  sha256 "$2"
  license "MIT"

  depends_on macos: :ventura

  def install
    bin.install "simtool"
  end

  test do
    assert_match(/simtool version v?#{Regexp.escape(version.to_s)}/, shell_output("#{bin}/simtool --version"))
  end
end
EOF
