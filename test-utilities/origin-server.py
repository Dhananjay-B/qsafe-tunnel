from flask import Flask, request, jsonify
from datetime import datetime, timezone

app = Flask(__name__)


@app.get("/")
def home():
    return jsonify(message="Hello from Origin Server!")


@app.get("/health")
def health():
    return jsonify(status="healthy")


@app.get("/time")
def time():
    return jsonify(timestamp=datetime.now(timezone.utc).isoformat())


@app.post("/echo")
def echo():
    return jsonify(
        message="Data received successfully",
        data=request.get_json()
    )


@app.get("/headers")
def headers():
    return jsonify(dict(request.headers))


if __name__ == "__main__":
    app.run(host="127.0.0.1", port=8000)