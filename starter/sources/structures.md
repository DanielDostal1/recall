# Choosing a data structure

## Stacks and queues

A stack removes the most recently added item first. A queue removes the oldest item first. Think undo history
versus a line at the store. Both can use arrays; what distinguishes them is their removal rule.

## Hash tables

A hash function turns a key into a number used to find its bucket. Distinct keys can lead to the same bucket.
One solution stores a list of entries there and compares the full key on lookup. With well-distributed keys and
enough buckets, the average lookup takes constant time. A long collision chain can make it linear.
