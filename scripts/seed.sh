#!/usr/bin/env bash
# Publish a handful of sample events into the Kafka topics so you can
# hit the REST API and see non-zero counters.
#
# Requires: docker compose stack up (see `make up`).
# Usage:    ./scripts/seed.sh
set -euo pipefail

KAFKA_CONTAINER="${KAFKA_CONTAINER:-$(docker compose ps -q kafka)}"
if [[ -z "${KAFKA_CONTAINER}" ]]; then
  echo "error: kafka container is not running. Run 'make up' first." >&2
  exit 1
fi

publish() {
  local topic="$1"
  local payload="$2"
  docker exec -i "${KAFKA_CONTAINER}" \
    kafka-console-producer --bootstrap-server localhost:9092 --topic "${topic}" \
    <<< "${payload}"
}

now() { date -u +"%Y-%m-%dT%H:%M:%SZ"; }
day_offset() {
  # $1 = days offset (negative for past). GNU date.
  date -u -d "$1 days" +"%Y-%m-%dT%H:%M:%SZ"
}

echo "==> seeding post-events"
# Post p-1 is a hot post; p-2 is less popular; p-3 has only views.
for i in 1 2 3 4 5 6 7 8 9 10; do
  publish "post-events" "{\"entity_type\":\"post\",\"entity_id\":\"p-1\",\"user_id\":\"u-$((i % 4 + 1))\",\"action\":\"view\",\"timestamp\":\"$(day_offset -$((i % 3)))\"}"
done
for i in 1 2 3 4 5; do
  publish "post-events" "{\"entity_type\":\"post\",\"entity_id\":\"p-1\",\"user_id\":\"u-$((i % 3 + 1))\",\"action\":\"like\",\"timestamp\":\"$(day_offset -$((i % 3)))\"}"
done
for i in 1 2; do
  publish "post-events" "{\"entity_type\":\"post\",\"entity_id\":\"p-1\",\"user_id\":\"u-1\",\"action\":\"comment\",\"timestamp\":\"$(now)\"}"
done

for i in 1 2 3; do
  publish "post-events" "{\"entity_type\":\"post\",\"entity_id\":\"p-2\",\"user_id\":\"u-5\",\"action\":\"view\",\"timestamp\":\"$(now)\"}"
done
publish "post-events" "{\"entity_type\":\"post\",\"entity_id\":\"p-2\",\"user_id\":\"u-5\",\"action\":\"like\",\"timestamp\":\"$(now)\"}"

for i in 1 2 3 4; do
  publish "post-events" "{\"entity_type\":\"post\",\"entity_id\":\"p-3\",\"user_id\":\"u-$i\",\"action\":\"view\",\"timestamp\":\"$(now)\"}"
done

echo "==> seeding promo-events"
# Promo pr-1 is the popular one.
for i in 1 2 3 4 5 6 7 8; do
  publish "promo-events" "{\"entity_type\":\"promo\",\"entity_id\":\"pr-1\",\"user_id\":\"u-$((i % 3 + 1))\",\"action\":\"view\",\"timestamp\":\"$(day_offset -$((i % 3)))\"}"
done
for i in 1 2 3; do
  publish "promo-events" "{\"entity_type\":\"promo\",\"entity_id\":\"pr-1\",\"user_id\":\"u-$i\",\"action\":\"click\",\"timestamp\":\"$(now)\"}"
done
publish "promo-events" "{\"entity_type\":\"promo\",\"entity_id\":\"pr-1\",\"user_id\":\"u-1\",\"action\":\"comment\",\"timestamp\":\"$(now)\"}"

for i in 1 2; do
  publish "promo-events" "{\"entity_type\":\"promo\",\"entity_id\":\"pr-2\",\"user_id\":\"u-9\",\"action\":\"view\",\"timestamp\":\"$(now)\"}"
done
publish "promo-events" "{\"entity_type\":\"promo\",\"entity_id\":\"pr-2\",\"user_id\":\"u-9\",\"action\":\"click\",\"timestamp\":\"$(now)\"}"

echo "==> done. Wait ~5s for the consumer to flush, then try:"
echo "  curl -s localhost:8080/api/v1/posts/p-1/stats | jq"
echo "  curl -s 'localhost:8080/api/v1/posts/top?metric=like' | jq"
echo "  curl -s 'localhost:8080/api/v1/promos/top?metric=click' | jq"
