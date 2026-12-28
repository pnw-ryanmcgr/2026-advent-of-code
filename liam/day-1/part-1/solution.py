
vals = {}
tops = [0,0,0]

with open("input", "r", encoding="utf-8") as f:
    lines = f.read().splitlines()
    for line in lines:
        if line not in vals:
            vals[line] = 1
        else:
            vals[line] += 1

sorted_vals = dict(sorted(vals.items(), key=lambda item: item[1], reverse = True))
sorted_keys = list(sorted_vals.keys())

# Part 1
print(int(sorted_keys[0])*int(sorted_keys[1])*int(sorted_keys[2]))

reversed = sorted_keys[-3:]

# Part 2
print(int(reversed[0])*int(reversed[1])*int(reversed[2]))





# ignore this... This will be dissected. I understand that when something that is the highest frequency
# occurs, it nukes everything. I want to see if I can figure something out though to make this work.
# for num in vals:
#     for i in range(0,3):
#         if vals[num] > tops[i]:
#             tops[i] = int(num)
#     # print(tops)
# print(tops)

# print(sorted_vals)
