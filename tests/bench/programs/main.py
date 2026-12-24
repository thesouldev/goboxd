import collections, json, random, re

random.seed(1)
counts = collections.Counter(random.randrange(100) for _ in range(200000))
print(len(json.dumps(counts)))
