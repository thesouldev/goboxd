import threading, time, urllib.request
from flask import Flask

app = Flask(__name__)
app.add_url_rule("/", view_func=lambda: "hello")
threading.Thread(target=lambda: app.run(port=5000), daemon=True).start()
for _ in range(100):
    try:
        print(urllib.request.urlopen("http://127.0.0.1:5000/").read().decode())
        break
    except OSError:
        time.sleep(0.05)
