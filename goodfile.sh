#!/bin/bash
# create-file.sh

# the filename containing many special characters — constructed with $'...' so we can escape safely
name=$'\\\"\\?$\'ChouMi\'$?\\\"'

# write exactly "01" (no newline) into the file with that name
printf '01' >"$name"
