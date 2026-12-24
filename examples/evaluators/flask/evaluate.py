"""Evaluates the Flask application in /work/app.py over HTTP."""
import json
import subprocess
import time
import urllib.request

URL = "http://127.0.0.1:5000"


def get(path):
    with urllib.request.urlopen(URL + path, timeout=2) as response:
        return response.read().decode()


def wait_until_up(app):
    while app.poll() is None:
        try:
            return get("/")
        except OSError:
            time.sleep(0.05)
    return None


app = subprocess.Popen(
    ["run-submission", "flask", "--app", "/work/app.py", "run"],
    stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
)
wait_until_up(app)
score = 0
for path, expected in [("/", "home"), ("/add/2/3", "5")]:
    try:
        score += 50 if get(path) == expected else 0
    except OSError:
        pass
app.terminate()
print(json.dumps({"score": score}))
