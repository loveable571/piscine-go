echo '#!/bin/bash

if [ -z "$HERO_ID" ]; then
    echo "Error: HERO_ID environment variable is not set" >&2
    exit 1
fi

curl -s "https://acad.learn2earn.ng/assets/superhero/all.json" | \
jq -r --arg id "$HERO_ID" '\''.[] | select(.id == ($id | tonumber)) | .connections.relatives'\'' | \
sed '\''s/\\n/\n/g'\''' > myfamily.sh
