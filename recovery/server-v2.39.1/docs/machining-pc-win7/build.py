"""Build the Win7 x64 client and installer with Go 1.20.14 and NSIS 3.11."""

import argparse
import os
from pathlib import Path
import shutil
import subprocess
import tempfile


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path)
    parser.add_argument("--go", default="go", help="path to the Go 1.20.14 compiler")
    parser.add_argument("--client-output", type=Path, help="also save the client for isolated testing")
    args = parser.parse_args()
    compiler = shutil.which(args.go)
    if not compiler or subprocess.check_output([compiler, "version"], text=True).split()[2] != "go1.20.14":
        parser.error("the legacy Windows client requires Go 1.20.14")
    output = args.output.resolve()
    if output.exists() or args.client_output and args.client_output.exists():
        parser.error("release outputs must be new files")

    source = Path(__file__).resolve().parent
    server = source.parent.parent
    shared_sources = ("machining_pc_client.go", "machining_pc_windows.go", "machining_popup_windows.go", "desktop_abi.go")
    with tempfile.TemporaryDirectory(prefix="alpha-win7-") as directory:
        build = Path(directory)
        for path in [*(server / name for name in shared_sources), *sorted(source.glob("*.go")), source / "go.mod"]:
            shutil.copyfile(path, build / path.name)
        client = build / "AlphaMachiningPCAlerts-Win7-1.4.211.exe"
        env = {**os.environ, "GOOS": "windows", "GOARCH": "amd64", "CGO_ENABLED": "0", "GOFLAGS": "", "GOWORK": "off"}
        subprocess.run([compiler, "build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w -H=windowsgui", "-o", client.name, "."], cwd=build, env=env, check=True)
        installer = build / "Alpha-Machining-PC-Alerts-Windows7-x64-Setup.exe"
        subprocess.run(
            ["makensis", "-WX", "-DWIN7", f"-DPAYLOAD={client}", f"-DSETUP={installer}", str(source.parent / "machining-pc-installer/setup.nsi")],
            check=True,
        )
        with output.open("xb") as file:
            file.write(installer.read_bytes())
        if args.client_output:
            with args.client_output.open("xb") as file:
                file.write(client.read_bytes())


if __name__ == "__main__":
    main()
