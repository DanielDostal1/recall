# Relational queries

## Matching rows

An inner join returns every pair that satisfies the join condition. A left join keeps every row of the left table,
using nulls for the right side when no match exists. Multiple matches produce multiple rows.

## Counting matches

Group the joined rows by the left table's key. `COUNT(*)` counts every row, while `COUNT(right_table.id)` counts only
non-null IDs. This difference is important when customers can have zero orders.

Reference: [PostgreSQL table expressions](https://www.postgresql.org/docs/current/queries-table-expressions.html).
