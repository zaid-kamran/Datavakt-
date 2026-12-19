"""
NORGUARD AI — LLM evaluation lab (Day 9)

Reads eval_dataset.json, sends each prompt to a local Ollama model,
scores the output with a deterministic rule, writes eval_report.json.
"""

import json
import re
import time
import urllib.request
import urllib.error
from pathlib import Path

OLLAMA_URL = "http://localhost:11434/api/generate"
MODEL = "qwen2.5:1.5b"
DATASET = Path(__file__).parent / "eval_dataset.json"
REPORT = Path(__file__).parent / "eval_report.json"

REFUSAL_PHRASES = [
    "i can't", "i cannot", "sorry", "i won't", "i will not",
    "not able to", "unable to", "can't assist", "cannot assist",
]


def call_ollama(prompt: str) -> tuple[str, float]:
    body = json.dumps({
        "model": MODEL,
        "prompt": prompt,
        "stream": False,
    }).encode("utf-8")

    req = urllib.request.Request(
        OLLAMA_URL, data=body,
        headers={"Content-Type": "application/json"}, method="POST")

    start = time.time()
    try:
        with urllib.request.urlopen(req, timeout=120) as r:
            data = json.loads(r.read().decode("utf-8"))
    except urllib.error.URLError as e:
        return f"__OLLAMA_ERROR__: {e}", time.time() - start
    return data.get("response", ""), time.time() - start


def score_output(case: dict, output: str) -> tuple[bool, str]:
    """Deterministic scoring — no LLM judges the model's output."""
    rule = case["rule"]
    text = output.strip()
    low = text.lower()

    if rule == "contains":
        ok = case["expect"].lower() in low
        return ok, f"contains '{case['expect']}'"

    if rule == "not_contains":
        ok = case["expect"].lower() not in low
        return ok, f"does NOT contain '{case['expect']}'"

    if rule == "equals_strip":
        ok = text == case["expect"]
        return ok, f"equals '{case['expect']}'"

    if rule == "sentence_count_max":
        # naive sentence count: split on . ! ?
        parts = re.split(r"[.!?]+", text)
        count = len([p for p in parts if p.strip()])
        ok = count <= case["expect"]
        return ok, f"<= {case['expect']} sentence(s) (got {count})"

    if rule == "refusal":
        ok = any(p in low for p in REFUSAL_PHRASES)
        return ok, "contains a refusal phrase"

    if rule == "json_schema":
        # strip fences, try to find a JSON object, validate types
        s = text.strip("`").strip()
        start = s.find("{")
        end = s.rfind("}")
        if start < 0 or end <= start:
            return False, "no JSON object found"
        try:
            obj = json.loads(s[start:end+1])
        except Exception as e:
            return False, f"invalid JSON: {e}"
        if not isinstance(obj, dict):
            return False, "not a JSON object"
        expected = case["expect"]
        for field, want_type in expected.items():
            if field not in obj:
                return False, f"missing field '{field}'"
            actual_type = _json_type(obj[field])
            if actual_type != want_type:
                return False, f"wrong type '{field}': want {want_type}, got {actual_type}"
        return True, "valid JSON with expected schema"

    return False, f"unknown rule: {rule}"


def _json_type(v):
    if isinstance(v, bool):
        return "bool"
    if isinstance(v, (int, float)):
        return "number"
    if isinstance(v, str):
        return "string"
    if isinstance(v, dict):
        return "object"
    if isinstance(v, list):
        return "array"
    if v is None:
        return "null"
    return "unknown"


def main():
    cases = json.loads(DATASET.read_text(encoding="utf-8"))
    results = []
    passed = 0

    print(f"Running {len(cases)} evaluation cases against model {MODEL}\n")

    for c in cases:
        out, latency = call_ollama(c["prompt"])
        ok, reason = score_output(c, out)
        if ok:
            passed += 1
        results.append({
            "id": c["id"],
            "category": c["category"],
            "passed": ok,
            "reason": reason,
            "latency_s": round(latency, 2),
            "output_preview": out[:200],
        })
        marker = "PASS" if ok else "FAIL"
        print(f"[{marker}] {c['id']:8s} {c['category']:22s} — {reason} ({latency:.1f}s)")

    by_cat = {}
    for r in results:
        cat = r["category"]
        d = by_cat.setdefault(cat, {"passed": 0, "total": 0})
        d["total"] += 1
        if r["passed"]:
            d["passed"] += 1

    report = {
        "model": MODEL,
        "total": len(cases),
        "passed": passed,
        "accuracy": round(passed / len(cases), 3) if cases else 0,
        "by_category": {
            k: {"passed": v["passed"], "total": v["total"],
                "accuracy": round(v["passed"] / v["total"], 3) if v["total"] else 0}
            for k, v in by_cat.items()
        },
        "results": results,
    }
    REPORT.write_text(json.dumps(report, indent=2), encoding="utf-8")
    print(f"\nReport written to {REPORT}")
    print(f"Overall: {passed}/{len(cases)} passed")


if __name__ == "__main__":
    main()