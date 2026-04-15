#!/bin/bash
# ReadELF - ELF file analyzer
# Analyze ELF binary format

FILE="$2"

usage() {
    cat << 'EOF'
ReadELF - ELF Binary Analyzer
Usage: readelf <option> <file>

Options:
  -h   ELF header
  -S   Section headers
  -s   Symbol table
  -d   Dynamic section
  -r   Relocations
  -x   Hex dump of section
  -p   Printable strings

Examples:
  readelf -h /bin/ls
  readelf -S /bin/ls
  readelf -s /bin/ls | grep main
EOF
}

[ -z "$FILE" ] && { usage; exit 1; }
[ ! -f "$FILE" ] && { echo "File not found: $FILE"; exit 1; }

command -v readelf &>/dev/null || {
    apt-get install -y binutils 2>/dev/null
}

case "$1" in
    -h) readelf -h "$FILE" ;;
    -S) readelf -S "$FILE" ;;
    -s) readelf -s "$FILE" ;;
    -d) readelf -d "$FILE" ;;
    -r) readelf -r "$FILE" ;;
    -x) readelf -x "$3" "$FILE" ;;
    -p) strings "$FILE" ;;
    *)  usage ;;
esac
