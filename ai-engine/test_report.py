import json
from pathlib import Path


def test_eval_report_is_valid_json():
    path = Path(__file__).parent / "eval_report.json"
    data = json.loads(path.read_text(encoding="utf-8"))
    assert data, "report should not be empty"


def test_eval_dataset_is_valid_json():
    path = Path(__file__).parent / "eval_dataset.json"
    data = json.loads(path.read_text(encoding="utf-8"))
    assert data, "dataset should not be empty"