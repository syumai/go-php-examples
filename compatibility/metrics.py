"""Check PHPUnit summaries against PHP CLI and the reviewed coverage floor."""

import re
from dataclasses import dataclass


@dataclass(frozen=True)
class Summary:
    tests: int
    assertions: int
    skipped: int = 0
    risky: int = 0

    @classmethod
    def parse(cls, text):
        ok = re.fullmatch(r"OK \((\d+) tests?, (\d+) assertions?\)", text)
        if ok:
            return cls(*map(int, ok.groups()))
        counts = dict(re.findall(r"(Tests|Assertions|Skipped|Risky): (\d+)", text))
        if not {"Tests", "Assertions"} <= counts.keys():
            raise ValueError(f"Unrecognized PHPUnit summary: {text}")
        return cls(*(int(counts.get(k, 0)) for k in ("Tests", "Assertions", "Skipped", "Risky")))


def regressions(native, guest, floor):
    if native.tests != guest.tests:
        yield "different test counts"
    if guest.tests < floor["tests"]:
        yield "fewer tests than baseline"
    if guest.assertions < max(floor["assertions"], native.assertions - floor["assertion_gap"]):
        yield "fewer assertions than expected"
    if guest.skipped > min(floor["skipped"], native.skipped + floor["skip_gap"]):
        yield "additional skips"
    if guest.risky > min(floor["risky"], native.risky):
        yield "additional risky tests"
