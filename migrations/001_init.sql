-- ClickHouse schema for the stats service.
-- Run inside the `stats` database (CLICKHOUSE_DB=stats in .env).

CREATE DATABASE IF NOT EXISTS stats;

-- Main events table. One row per user action.
--
-- Ordering key is (entity_type, entity_id, event_ts) because the most
-- frequent read patterns are:
--   * "all events for post X" (counters + dynamics) — prefix match
--   * "daily rollup for post X"                      — prefix + range
--
-- The aggregating queries for "top" scans are full-shard but stay fast
-- because of the small number of distinct (entity_type, action) prefixes
-- and ClickHouse's columnar storage.
CREATE TABLE IF NOT EXISTS stats.events
(
    entity_type LowCardinality(String),   -- 'post' | 'promo'
    entity_id   String,
    user_id     String,
    action      LowCardinality(String),   -- 'view' | 'like' | 'comment' | 'click'
    event_ts    DateTime64(3, 'UTC'),
    event_date  Date MATERIALIZED toDate(event_ts)
)
ENGINE = MergeTree
PARTITION BY toYYYYMM(event_ts)
ORDER BY (entity_type, entity_id, event_ts)
SETTINGS index_granularity = 8192;

-- Pre-aggregated daily counters. Lets "dynamics" queries skip straight
-- to counting at the day level instead of grouping every raw event.
-- SummingMergeTree sums the `cnt` column on parts merge, so inserting
-- one row per event converges to one row per (entity, action, day).
CREATE TABLE IF NOT EXISTS stats.events_daily
(
    entity_type LowCardinality(String),
    entity_id   String,
    action      LowCardinality(String),
    event_date  Date,
    cnt         UInt64
)
ENGINE = SummingMergeTree
PARTITION BY toYYYYMM(event_date)
ORDER BY (entity_type, entity_id, action, event_date);

-- Materialized view that keeps events_daily populated from raw events.
CREATE MATERIALIZED VIEW IF NOT EXISTS stats.events_daily_mv
TO stats.events_daily AS
SELECT
    entity_type,
    entity_id,
    action,
    toDate(event_ts) AS event_date,
    count()          AS cnt
FROM stats.events
GROUP BY entity_type, entity_id, action, event_date;
