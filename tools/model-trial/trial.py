#!/usr/bin/env python3
"""Tries a model with the station's own questions and tools, on made-up data.

It starts a second, simulated station in a container of its own, asks the model, scores the
answers against what that station recorded, and removes the container. It never touches the real
station, its journal, or the receiver. Needs Docker, the image aetherrf:local, and Ollama.

    python3 trial.py --model qwen3.5:9b --rounds 3
"""
import argparse
import json
import re
import subprocess
import sys
import time
import urllib.error
import urllib.request

NAME = "aetherrf-model-trial"


class Problem(Exception):
    """Something that ends the trial, in words for the person."""


def docker(*args):
    try:
        done = subprocess.run(["docker", *args], capture_output=True, text=True, check=False)
    except FileNotFoundError as err:
        raise Problem("Docker is not installed here, or not running.") from err
    if done.returncode:
        raise Problem(f"docker {args[0]} failed: {done.stderr.strip()}")
    return done.stdout.strip()


class Station:
    """The simulated station, reached as its owner."""

    def __init__(self, image):
        docker("run", "-d", "--rm", "--name", NAME, "-p", "127.0.0.1::8437",
               "--cap-drop", "ALL", "--security-opt", "no-new-privileges:true",
               "-e", "AETHERRF_MODE=simulation", "-e", "AETHERRF_STATION_ID=model-trial",
               "-e", "AETHERRF_LISTEN=0.0.0.0:8437", "-e", "AETHERRF_ALLOW_PLAINTEXT=true", image)
        self.url = "http://" + docker("port", NAME, "8437").splitlines()[0]
        self.secret = ""
        self.wait(lambda: self.call("GET", "/v1/health"), 60, "The simulated station did not start.")
        self.secret = json.loads(docker("exec", NAME, "aetherrf", "enroll", "--name", "trial", "--kind", "owner"))["secret"]

    def call(self, method, path, body=None, key=None):
        headers = {"Content-Type": "application/json"}
        if self.secret:
            headers["Authorization"] = "Bearer " + self.secret
        if key:
            headers["Idempotency-Key"] = key
        data = None if body is None else json.dumps(body).encode()
        request = urllib.request.Request(self.url + path, data, headers, method=method)
        try:
            with urllib.request.urlopen(request, timeout=60) as answer:
                return json.loads(answer.read() or b"null")
        except urllib.error.HTTPError as err:
            raise Problem(f"{method} {path} answered {err.code}: {err.read(300).decode(errors='replace')}") from err

    @staticmethod
    def wait(ask, seconds, otherwise):
        """Asks until the answer is not empty."""
        end = time.time() + seconds
        while time.time() < end:
            try:
                if (got := ask()):
                    return got
            except (Problem, OSError):
                pass
            time.sleep(1)
        raise Problem(otherwise)

    def record(self, profile):
        """Makes one simulated record, and returns it."""
        job = self.call("POST", "/v1/jobs", {"profile_id": profile, "start_within_seconds": 300}, key=f"{profile}-{time.time()}")

        def done():
            now = self.call("GET", "/v1/jobs/" + job["id"])
            return now if now["state"] not in ("queued", "running", "stopping") else None
        ended = self.wait(done, 300, f"The simulated scan {profile} did not end.")
        if ended["state"] != "succeeded":
            raise Problem(f"The simulated scan {profile} ended as {ended['state']}.")
        return self.call("GET", "/v1/observations/" + ended["observation_id"])

    def connect(self, model):
        """Finds Ollama as the page does, and chooses the model."""
        tried = self.call("POST", "/v1/admin/connections/search", {"program": "ollama"})["tried"]
        found = [t for t in tried if t["answer"]["state"] == "listed"]
        if not found:
            raise Problem("Ollama was not found. The page finds it under Settings, Models: is it running?")
        for one in found:
            if any(m["name"] == model for m in one["answer"]["models"]):
                self.call("PUT", "/v1/admin/connections/model", {"url": one["url"], "model": model})
                return
        raise Problem(f"Ollama does not have {model}. Run: ollama pull {model}")

    def loaded(self, model):
        listed = self.call("POST", "/v1/admin/connections/model/models")
        return next((m for m in listed.get("models", []) if m["name"] == model), {})

    def ask(self, question, about=None, depth="plain", again=None):
        body = {"question": question, "depth": depth}
        if again:
            talk = self.call("POST", f"/v1/discussions/{again}/questions", body)
        else:
            talk = self.call("POST", "/v1/discussions", {**body, "about": about or {}})
        while talk["state"] == "answering":
            time.sleep(1)
            talk = self.call("GET", "/v1/discussions/" + talk["id"])
        return talk


def says(text, *numbers):
    """Whether each number is in the text, however it is grouped."""
    plain = re.sub(r"(?<=\d)[,\u202f\u00a0 ](?=\d{3}\b)", "", text)
    return all(re.search(rf"(?<![\d.]){re.escape(n)}(?!\d)", plain) for n in numbers)


def mhz(signal):
    return f"{signal['frequency_hz'] / 1e6:.1f}"


def questions(st, fm, planes):
    """Yields a name, how to ask, and how to score. A score is None if right, or what is wrong.

    Nobody can score the last one by itself. It only shows whether a long answer comes to its end.
    """
    by_level = sorted(fm["signals"], key=lambda s: s["level_db"])
    weakest, strongest = by_level[0], by_level[-1]
    highest = max((a for a in planes if "altitude_ft" in a), key=lambda a: a["altitude_ft"])
    about = {"observation_id": fm["id"]}

    def level(signal):
        return lambda text, _: None if says(text, mhz(signal)) and says(text, f"{abs(signal['level_db']):g}") else "wrong signal or level"

    def used(sources, *tools):
        return any(s["tool"] in tools for s in sources)

    def aircraft(text, sources):
        if len(sources) < 3:
            return "did not look the aircraft up"
        return None if highest["callsign"] in text and says(text, str(highest["altitude_ft"])) else "wrong aircraft or height"

    def purpose(text, sources):
        if not used(sources[2:], "aetherrf_explain_frequency", "aetherrf_find_signals"):
            return "did not look the frequency up"
        return None if re.search(r"emergenc|distress", text, re.I) else "does not say what it is for"

    def newest(text, sources):
        if len(sources) < 3:
            return "did not look up both records"
        for word in ("FM radio", "Wi-Fi"):
            rows = [o for o in st.call("GET", "/v1/observations?limit=50")["observations"] if word in o["description"]]
            tops = [max(o["signals"], key=lambda s: s["level_db"]) for o in rows if o.get("signals")]
            if not any(says(text, mhz(t)) or says(text, f"{t['frequency_hz'] / 1e6:.0f}") for t in tops):
                return "wrong " + word + " signal"
        return None

    yield "strongest", lambda _: st.ask("Which signal here is the strongest, how strong is it, and what is it probably?", about), level(strongest)
    yield "follow-up", lambda before: st.ask("And which one is the weakest, and how strong is that?", again=before), level(weakest)
    yield "aircraft", lambda _: st.ask("Which aircraft did the station hear, and which one was highest?"), aircraft
    yield "frequency", lambda _: st.ask("What is 121.5 MHz used for, and did we ever look at it?"), purpose
    yield "two records", lambda _: st.ask("What is the strongest signal in our newest FM radio scan, and in our newest 2.4 GHz Wi-Fi scan?"), newest
    yield "explain", lambda _: st.ask("Explain step by step how this reading came about, from the antenna to the record.", about, "technical"), lambda *_: None


def judge(talk, right):
    turn = talk["turns"][-1]
    if turn["state"] != "answered":
        return turn.get("reason", turn["state"])
    if turn.get("cut"):
        return "cut off at the limit"
    text = "".join(p["text"] for p in turn["parts"])
    kinds = {p["kind"] for p in turn["parts"]}
    wrong = right(text, talk["sources"])
    if not wrong and "source" not in kinds:
        return "right, but names no source"
    if not wrong and "not_found" in kinds:
        return "right, with a figure that is in no source"
    return wrong


def is_right(why):
    return why is None or why.startswith(("right", "finished"))


def trial(st, model, rounds, show):
    fm = st.record("fm_baseline")
    heard = st.record("find-aircraft-messages")
    planes = st.call("GET", f"/v1/observations/{heard['id']}/aircraft")["aircraft"]
    st.record("ism_2g4")
    st.record("local_sensors_433")
    # Now the two newest records, which every question starts with, do not have the answers.
    st.record("maritime_ais_band")
    st.connect(model)
    rows, good, total = {}, 0, 0
    for turn in range(rounds):
        before = None
        for name, ask, right in questions(st, fm, planes):
            began = time.time()
            talk = ask(before)
            before = talk["id"]
            why, last = judge(talk, right), talk["turns"][-1]
            wrote = last.get("tokens", {}).get("out", 0)
            if name != "explain":
                good, total = good + is_right(why), total + 1
            rows.setdefault(name, []).append((why, time.time() - began, wrote))
            if name == "explain" and is_right(why):
                rows[name][-1] = ("finished, not scored", *rows[name][-1][1:])
            print(f"  round {turn + 1}, {name}: {rows[name][-1][0] or 'right'}", file=sys.stderr)
            if show:
                print("    " + "".join(p["text"] for p in last["parts"]).replace("\n", "\n    "), file=sys.stderr)
    now = st.loaded(model)
    print(f"\n--- copy from here ---\n{model}, {now.get('parameters', '?')} {now.get('quantization', '?')}, {good} of {total} right")
    if now.get("memory_bytes"):
        print(f"memory {now['memory_bytes'] / 1e9:.1f} GB, on the graphics card {now.get('graphics_memory_bytes', 0) / 1e9:.1f} GB, "
              f"context {now.get('context_tokens', '?')}")
    for name, got in rows.items():
        right = sum(is_right(w) for w, _, _ in got)
        notes = "; ".join(sorted({w for w, _, _ in got if w}))
        print(f"{name:12} {right}/{len(got)}  {max(s for _, s, _ in got):4.0f} s  {max(t for _, _, t in got):5} tokens written  {notes}")
    print("Seconds and tokens are the most in any round, thoughts included.\n--- to here ---")


def main():
    options = argparse.ArgumentParser(description="Tries a model with the station's questions, on made-up data.")
    options.add_argument("--model", default="qwen3.5:9b")
    options.add_argument("--rounds", type=int, default=3)
    options.add_argument("--image", default="aetherrf:local")
    options.add_argument("--show", action="store_true", help="also print the answers")
    given = options.parse_args()
    started = False
    try:
        if docker("ps", "-aq", "--filter", f"name=^{NAME}$"):
            raise Problem(f"A trial is running already. If not, remove its container: docker rm -f {NAME}")
        started = True
        print("Starting a simulated station. Your own one is not touched.", file=sys.stderr)
        trial(Station(given.image), given.model, given.rounds, given.show)
    except (Problem, OSError) as err:
        sys.exit(f"The trial stopped: {err}")
    except KeyboardInterrupt:
        sys.exit("Stopped.")
    finally:
        if started:
            subprocess.run(["docker", "rm", "-f", "-v", NAME], capture_output=True, check=False)


if __name__ == "__main__":
    main()
