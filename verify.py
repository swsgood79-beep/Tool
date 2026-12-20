"""Check each archived source file before a recovery build."""
from hashlib import sha256
from pathlib import Path

root = Path(__file__).resolve().parent
lines = (root / 'SHA256SUMS').read_text(encoding='utf-8').splitlines()
for line in lines:
    digest, name = line.split('  ', 1)
    if sha256((root / name).read_bytes()).hexdigest() != digest:
        raise SystemExit('Hash mismatch: ' + name)
print('PASS', len(lines), 'source and recovery files')
