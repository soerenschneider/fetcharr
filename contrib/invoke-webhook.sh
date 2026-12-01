#!/usr/bin/sh

HOST="your-fileserver.tld"
# must match webhook_server.base_url in fetcharr's config, e.g. "/fetcharr", leave empty if not configured
BASE_URL=""
# must match webhook_server.secret in fetcharr's config, leave empty if no secret is configured
SECRET=""

curl --connect-timeout 5 \
      --max-time 10 \
      --retry 5 \
      --retry-delay 5 \
      --retry-max-time 40 \
      --fail \
      ${SECRET:+-H "Authorization: Bearer ${SECRET}"} \
      -X POST "http://${HOST}:9999${BASE_URL}/api/v1/sync"
