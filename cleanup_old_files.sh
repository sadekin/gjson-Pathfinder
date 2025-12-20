#!/bin/bash
cd /Users/skhan/Documents/gjson/gjson/pathfinder
rm -f pathpicker.go pathpicker_test.go rename.sh
echo "Cleanup complete - removed old pathpicker files"
ls -la *.go | grep -v pathpicker || echo "All pathpicker files removed successfully"
