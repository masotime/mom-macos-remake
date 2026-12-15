"""Run a command and its children with a disposable Go build cache."""

import os
import signal
import subprocess
import sys
import tempfile


def main(command):
    if not command:
        sys.exit("Usage: python3 macos/with_go_cache.py COMMAND [ARG ...]")

    # Keep the parent alive for cleanup when a build or test batch is stopped.
    # A separate group lets us forward the signal to indirect Go processes too.
    child = None
    pending = []

    def forward(signum, frame):
        if child is None:
            pending.append(signum)
            return
        try:
            os.killpg(child.pid, signum)
        except ProcessLookupError:
            pass  # The command already exited.

    for signum in (signal.SIGHUP, signal.SIGINT, signal.SIGTERM):
        signal.signal(signum, forward)

    with tempfile.TemporaryDirectory(prefix="mom-go-build-") as cache:
        cache = os.path.abspath(cache)
        print(f"Temporary Go cache: {cache}", file=sys.stderr, flush=True)
        env = dict(os.environ, GOCACHE=cache)
        with subprocess.Popen(command, env=env, start_new_session=True) as child:
            for signum in pending:
                forward(signum, None)
            status = child.wait()
        child = None
    return status if status >= 0 else 128 - status


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
