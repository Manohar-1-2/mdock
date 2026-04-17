from flask import Flask, jsonify
import socket

app = Flask(__name__)


@app.get("/")
def home():
    return jsonify(
        {
            "message": "Hello from mdock Flask container",
            "hostname": socket.gethostname(),
        }
    )


@app.get("/health")
def health():
    return "ok", 200


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=5000)
