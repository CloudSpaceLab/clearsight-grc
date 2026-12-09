"""Run the release's mutating test runner in a disposable frontend copy."""
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

REFERENCE = Path(__file__).resolve().parents[1]
FRONTEND = REFERENCE.parent / 'frontend'
with tempfile.TemporaryDirectory(prefix='clearsight-source-') as scratch:
    copy = Path(scratch) / 'frontend'
    shutil.copytree(FRONTEND, copy)
    result = subprocess.run([sys.executable, 'tests/run_release_checks.py'], cwd=copy)
    if result.returncode:
        sys.exit(result.returncode)
    summary = json.loads((copy / 'tests/validation-summary.json').read_text())
    report = {
        'runtime': subprocess.check_output(['node', '--version'], text=True).strip(),
        'passedModelWorkflow': summary['modelWorkflowChecks']['passed'],
        'failedModelWorkflow': summary['modelWorkflowChecks']['failed'],
        'routeActions': summary['routeActionChecks'],
        'build': summary['build'],
        'compilation': summary['compilation'],
    }
    (REFERENCE / 'source-baseline.json').write_text(json.dumps(report, indent=2) + '\n')
