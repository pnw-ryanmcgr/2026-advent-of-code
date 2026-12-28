
vals = {}

with open("input", "r", encoding="utf-8") as f:
    for line in f:line:
        if line not in vals:
            vals[line] = 1
        else:
            vals[line] += 1

print(vals)
