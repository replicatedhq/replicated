"""Measure real process startup and enforce local request budgets without credentials."""

import http.server
import json
import os
from pathlib import Path
import statistics
import subprocess
import sys
import tempfile
import threading
import time


class Vendor(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        self.server.calls.append(self.path)
        if self.path.split("?")[0] != "/vendor/v3/apps":
            self.send_error(404)
            return
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b'{"apps":[]}')

    def log_message(self, *args):
        pass


def check(binary, home, server):
    origin = f"http://127.0.0.1:{server.server_port}/vendor"
    env = dict(HOME=home, XDG_CONFIG_HOME=home, CI="true", PATH=os.environ["PATH"],
               REPLICATED_API_ORIGIN=origin, REPLICATED_API_TOKEN="test",
               NO_PROXY="127.0.0.1", HTTPS_PROXY="http://127.0.0.1:1")

    def run(*args):
        return subprocess.run([binary, *args], env=env, cwd=home, check=True,
                              timeout=10, capture_output=True).stdout

    # A warm file cache, fresh processes and medians reduce shared-runner noise.
    for args in [("--help",), ("release", "create", "--help"),
                 ("__complete", "rel"), ("version", "--output", "json")]:
        run(*args)
        samples = []
        for _ in range(15):
            start = time.perf_counter()
            output = run(*args)
            samples.append((time.perf_counter() - start) * 1000)
        if args[0] == "version":
            json.loads(output)
        median = statistics.median(samples)
        print(f"{' '.join(args)} median {median:.1f} ms (goal 25 ms)")
        # Tighten this guard after collecting stable runner baselines.
        if median > 100:
            raise RuntimeError(f"Startup exceeded 100 ms for {args}")
    if server.calls:
        raise RuntimeError(f"Unexpected vendor requests during startup {server.calls}")

    for args in [("app", "list", "--output", "json"), ("api", "get", "/v3/apps")]:
        server.calls.clear()
        json.loads(run(*args))
        if len(server.calls) != 1:
            raise RuntimeError(f"Expected one request for {args}, got {server.calls}")
    print(f"Binary size {binary.stat().st_size / 2**20:.1f} MiB")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as home, http.server.ThreadingHTTPServer(
            ("127.0.0.1", 0), Vendor) as server:
        server.calls = []
        threading.Thread(target=server.serve_forever, daemon=True).start()
        try:
            check(Path(sys.argv[1]).resolve(), home, server)
        finally:
            server.shutdown()
