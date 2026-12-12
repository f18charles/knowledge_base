#!/usr/bin/env bash
# new.sh — create a new entry from a template.
# Usage: ./scripts/new.sh <template-name> <path/to/new-file.md>
# Template name is the basename without .md (e.g. concept, system-design, decision-record).

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TEMPLATES_DIR="$REPO_ROOT/templates"

if [[ $# -lt 2 ]]; then
  echo "Usage: $0 <template-name> <path/to/new-file.md>"
  echo "Templates: $(ls "$TEMPLATES_DIR" | sed 's/\.md$//' | tr '\n' ' ')"
  exit 1
fi

TEMPLATE_NAME="$1"
TARGET="$2"

TEMPLATE_FILE="$TEMPLATES_DIR/$TEMPLATE_NAME.md"
if [[ ! -f "$TEMPLATE_FILE" ]]; then
  echo "Error: template '$TEMPLATE_NAME' not found in $TEMPLATES_DIR"
  exit 1
fi

if [[ -f "$TARGET" ]]; then
  echo "Error: $TARGET already exists."
  exit 1
fi

mkdir -p "$(dirname "$TARGET")"
TODAY="$(date +%Y-%m-%d)"
BASENAME="$(basename "$TARGET" .md)"

# Title from filename: kebab-case / snake_case → Title Case.
TITLE="$(echo "$BASENAME" | sed 's/[-_]/ /g')"
UPPER=""
for word in $TITLE; do
  first="${word:0:1}"
  first="${first^}"
  rest="${word:1}"
  word="${first}${rest}"
  if [[ -n "$UPPER" ]]; then
    UPPER="$UPPER $word"
  else
    UPPER="$word"
  fi
done
TITLE="$UPPER"

# Insert title and dates into the frontmatter block.
sed \
  -e "s|^title:.*|title: $TITLE|" \
  -e "s|^created:.*|created: $TODAY|" \
  -e "s|^updated:.*|updated: $TODAY|" \
  "$TEMPLATE_FILE" > "$TARGET"

echo "Created: $TARGET"
echo "Title:   $TITLE"
echo "Date:    $TODAY"
echo "Edit and fill in the body sections. Set status/verified-on after personal checking."