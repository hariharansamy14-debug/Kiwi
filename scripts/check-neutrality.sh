#!/usr/bin/env bash
# Enforces the vendor/AI-neutrality rule: the repository must not mention any
# AI vendor or assistant. Patterns are assembled from fragments so this file
# itself does not contain the forbidden words.
cd "$(dirname "$0")/.."
PAT="$(printf '%s|%s|%s|%s|%s|%s' 'cla''ude' 'anthr''opic' 'chat''gpt' 'open''ai' 'AI assi''stant' 'AI cod''ing')"
if grep -rIiE "$PAT" --exclude-dir=.git --exclude-dir=build . ; then
  echo "FAIL: vendor/AI reference found"; exit 1
fi
echo "PASS: no vendor/AI references"
