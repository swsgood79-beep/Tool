"""Package the verified PC 1.4.211 binary as a single per-user installer."""

import argparse
import hashlib
import json
from pathlib import Path
import subprocess
import tempfile
import zipfile


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    output = args.output.resolve()
    if output.exists():
        parser.error(f"Output already exists: {output}")

    source = Path(__file__).resolve().parent
    recovery = source.parent.parent
    windows_zip = recovery.parent / "server-builds" / "AlphaWorkComplete-Recovered-Windows-x64-v1.4.211.zip"
    manifest = json.loads((recovery / "audit/build-manifest-v1.4.211.json").read_text())
    with zipfile.ZipFile(windows_zip) as archive:
        binary = archive.read("AlphaWorkComplete-Recovered.exe")
    if hashlib.sha256(binary).hexdigest() != manifest["windows_gui_exe_sha256"]:
        raise ValueError("Windows executable does not match the published 1.4.211 build")

    with tempfile.TemporaryDirectory() as scratch:
        payload = Path(scratch) / "alerts.exe"
        installer = Path(scratch) / "Alpha-Machining-PC-Alerts-Setup.exe"
        payload.write_bytes(binary)
        subprocess.run(
            ["makensis", "-WX", f"-DPAYLOAD={payload}", f"-DSETUP={installer}", str(source / "setup.nsi")],
            check=True,
        )
        with output.open("xb") as file:
            file.write(installer.read_bytes())


if __name__ == "__main__":
    main()
