# /// script
# requires-python = ">=3.10"
# dependencies = ["z3-solver"]
# ///

import re
import sys

from z3 import Or, Real, Solver, sat


def solve(text, target):
    s = Solver()
    P = lambda n: (Real(n + ".x"), Real(n + ".y"))
    for line in text.strip().splitlines():
        if m := re.fullmatch(r"(\w+) is at (-?\d+),(-?\d+)", line):
            n, x, y = m.groups()
            s.add(P(n)[0] == int(x), P(n)[1] == int(y))
        elif m := re.fullmatch(r"(\w+) is ([+-]\d+),([+-]\d+) from (\w+)", line):
            n, dx, dy, a = m.groups()
            s.add(P(n)[0] == P(a)[0] + int(dx), P(n)[1] == P(a)[1] + int(dy))
        elif m := re.fullmatch(r"(\w+) is between (\w+) and (\w+)", line):
            n, a, b = m.groups()
            s.add(2 * P(n)[0] == P(a)[0] + P(b)[0], 2 * P(n)[1] == P(a)[1] + P(b)[1])

    assert s.check() == sat, "not valid"
    tx, ty = P(target)
    x, y = (
        s.model().eval(tx, model_completion=True),
        s.model().eval(ty, model_completion=True),
    )

    # Z3 returns *a* solution; make sure the target has no other possible value.
    s.add(Or(tx != x, ty != y))
    if s.check() == sat:
        raise ValueError(f"{target} is not pinned down by the instructions")
    return f"{x},{y}"


if __name__ == "__main__":
    text = open(sys.argv[1]).read()
    for name in sys.argv[2:] or ["SHOVEL", "X"]:
        try:
            print(name, solve(text, name))
        except ValueError as e:
            print(e)
