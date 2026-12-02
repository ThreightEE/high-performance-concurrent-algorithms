import sys
import random

v = int(sys.argv[1])
e = int(sys.argv[2])

print(f"{v} {e}")
for _ in range(e):
    # Source, Destination, Cost
    print(f"{random.randint(0, v-1)} {random.randint(0, v-1)} {random.randint(1, 1000)}")
