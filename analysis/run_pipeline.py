import subprocess
import sys
import os

scripts = [
    "import_data.py",
    "clean_data.py",
    "aggregate.py",
    "save_parquet.py",
    "duckdb_analysis.py",
    "visualize.py",
]

base_dir = os.path.dirname(os.path.abspath(__file__))

for script in scripts:
    path = os.path.join(base_dir, script)
    print(f"\n{'='*60}")
    print(f"Running {script}...")
    print(f"{'='*60}")
    result = subprocess.run([sys.executable, path], cwd=base_dir)
    if result.returncode != 0:
        print(f"[ERROR] {script} failed with code {result.returncode}")
        sys.exit(1)

print("\nPipeline completed successfully!")
