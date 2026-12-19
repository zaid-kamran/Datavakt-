from fastapi import FastAPI
from pydantic import BaseModel
from typing import Any

app = FastAPI(title="NORGUARD AI Engine", version="0.1.0")


class EvaluateRequest(BaseModel):
    output: str
    expected_schema: dict[str, str]


class EvaluationResult(BaseModel):
    passed: bool
    parsed: Any = None
    failures: list[str] = []


@app.get("/health")
def health():
    return {"status": "ok", "service": "norguard-ai-engine", "version": "0.1.0"}


@app.post("/evaluate", response_model=EvaluationResult)
def evaluate(req: EvaluateRequest) -> EvaluationResult:
    import json

    text = req.output.strip()
    if text.startswith("```"):
        text = text.strip("`")
        nl = text.find("\n")
        if nl >= 0:
            text = text[nl + 1:]
    try:
        parsed = json.loads(text)
    except Exception as e:
        return EvaluationResult(passed=False, failures=[f"invalid_json: {e}"])

    if not isinstance(parsed, dict):
        return EvaluationResult(passed=False, failures=["not_an_object"])

    failures: list[str] = []
    for field, expected in req.expected_schema.items():
        if field not in parsed:
            failures.append(f"missing_field:{field}")
            continue
        val = parsed[field]
        actual = _json_type(val)
        if actual != expected:
            failures.append(f"wrong_type:{field}:expected={expected},actual={actual}")

    return EvaluationResult(passed=len(failures) == 0, parsed=parsed, failures=failures)


def _json_type(v: Any) -> str:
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


if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8090)
