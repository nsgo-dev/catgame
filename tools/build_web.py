"""Run python3 tools/build_web.py to build the gh-pages tree in a fresh dist/pages directory."""
import json
from pathlib import Path
import re
import shutil
import subprocess
from tempfile import TemporaryDirectory

root = Path(__file__).resolve().parents[1]


def package(bundle, site):
    config = json.loads((bundle / "nsgo.json").read_text())
    site.mkdir()
    for asset in bundle.iterdir():
        if asset.name in ("index.html", "manifest.webmanifest") or asset.suffix in (".br", ".gz"):
            continue
        shutil.copy2(asset, site / asset.name)

    def resolve(match):
        stem, ext = match.groups()
        # A fresh NSGo build must contain exactly one fingerprint for each referenced asset.
        asset, = site.glob(f"{stem}.*.{ext}")
        return asset.name

    for source in (root / "web").iterdir():
        target = site / source.name
        if source.name in ("index.html", "manifest.webmanifest"):
            text = re.sub(r"{{([\w-]+)\.(js|css|png)}}", resolve, source.read_text())
            target.write_text(text)
        else:
            shutil.copy2(source, target)
    for name in ("wasm", "wasmGzip"):
        if (site / config[name]).stat().st_size != config[name + "Size"]:
            raise ValueError(f"Invalid {name} size")


def main():
    output = root / "dist/pages"
    if output.exists():
        raise SystemExit(f"Move the previous build out of {output} first.")
    output.parent.mkdir(exist_ok=True)
    module = "github.com/nsgo-dev/nsgo"
    version = subprocess.check_output(["go", "list", "-m", "-f", "{{.Version}}", module], cwd=root, text=True).strip()
    with TemporaryDirectory(dir=output.parent) as directory:
        build = Path(directory)
        subprocess.run(["go", "run", f"{module}/cmd/nsgo@{version}", "build", "-target", "web", "-output", str(build)], cwd=root, check=True)
        bundle, = build.glob("*-web")
        package(bundle, build / "pages")
        (build / "pages").rename(output)
    print(output)


if __name__ == "__main__":
    main()
