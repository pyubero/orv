#!/bin/bash
# Takes the pictures in docs/images/ again: run it when the dashboard's looks change.
# It builds orv and an invented project in a temporary folder. Needs Go, Git, Firefox and ffmpeg.
set -euo pipefail
cd "$(dirname "$0")/.."
images=$PWD/docs/images
tmp=$(mktemp -d)
trap 'kill $(jobs -p) 2>/dev/null; rm -rf "$tmp"' EXIT
go build -o "$tmp/orv" ./cmd/orv
mkdir -p "$images" "$tmp/recipe-box"
cd "$tmp/recipe-box"
export PATH=$tmp:$PATH GIT_CONFIG_GLOBAL=/dev/null
git init -q
git config user.name Sam
git config user.email sam@example.com

# at TIME WHO ARGUMENTS... runs orv and dates what it logs to TIME.
at() {
	local time who=$2 before=0
	time=$(date -u -d "@$(date -d "$1" +%s)" +%Y-%m-%dT%H:%M:%SZ)
	[ ! -e .orv/log.jsonl ] || before=$(wc -l <.orv/log.jsonl)
	shift 2
	ORV_AGENT=$who orv "$@" >"$tmp/said" 2>&1 || { cat "$tmp/said" >&2; exit 1; }
	sed -i "$((before + 1)),\$s/\"time\":\"[^\"]*\"/\"time\":\"$time\"/" .orv/log.jsonl
}
commit() {
	GIT_AUTHOR_DATE=$(date -d "$1" --iso-8601=seconds) GIT_COMMITTER_DATE=$(date -d "$1" --iso-8601=seconds) \
		git commit -q --allow-empty -m "$2" -m "Refs: $3"
}

at '4 days ago 09:00' Sam init
at '4 days ago 09:02' Sam new 'Save recipes on the device' --label backend --milestone v1.0
at '4 days ago 09:03' Sam new 'Recipe page with photo, ingredients and steps' --label design --milestone v1.0
at '4 days ago 09:05' Sam new 'Search recipes by ingredient' --label feature --milestone v1.0 --after 1 \
	--text 'Type "tomato, basil" and see every recipe that uses both.

Done when: a search over 1,000 recipes feels instant.'
at '4 days ago 09:06' developer start 1
at '4 days ago 09:08' designer start 2
commit '4 days ago 11:20' 'Store recipes in one file per recipe' orv-1
at '4 days ago 11:24' developer close 1 --note 'Recipes are saved as you type. Checked by closing the app halfway through.'
at '4 days ago 11:30' developer start 3
at '4 days ago 11:41' developer ask 'Should a search for "tomato" also find "cherry tomatoes"?' --issue 3 --kind decision --blocking \
	--option 'Yes: finds more, sometimes too much' --option 'No: exact ingredients only' --recommend 1
at '4 days ago 12:15' Sam answer q-1 1 --note 'But put the exact matches first.'
commit '4 days ago 15:02' 'Search recipes by ingredient' orv-3
at '4 days ago 15:10' developer note 3 'Search works. 1,000 recipes take 90 ms, so I am adding an index.'
commit '4 days ago 16:31' 'Add an index of ingredients' orv-3
at '4 days ago 16:40' developer close 3 --note 'Exact matches come first, then partial ones. Checked with 1,000 sample recipes: 4 ms per search.
Not checked: recipes in other languages.'
commit '3 days ago 10:12' 'Lay out the recipe page' orv-2
at '3 days ago 10:20' designer close 2 --note 'Looked at on a phone, a tablet and a wide screen.'
at '3 days ago 11:00' tester new 'Halving the servings gives wrong amounts' --label bug --milestone v1.0
at '3 days ago 11:01' tester start 4
commit '3 days ago 12:30' 'Round amounts after scaling, not before' orv-4
at '3 days ago 12:34' tester close 4 --note 'Amounts were rounded too early. A test covers 1 to 12 servings.'
at '3 days ago 16:00' Sam new 'Convert between grams and cups' --label feature --milestone v1.0
at '3 days ago 16:01' Sam new 'Import a recipe from a web page' --label feature --milestone v1.0
at '3 days ago 16:02' tester new 'The timer stops when the screen turns off' --label bug --milestone v1.0
at '3 days ago 16:04' Sam new 'Shopping list from several recipes' --label feature --milestone v1.0
at '3 days ago 16:05' Sam new 'Cook mode with large text' --label design --milestone v1.0
at '3 days ago 16:06' Sam new 'Share a recipe as a link' --label feature --milestone v1.1
at '3 days ago 16:07' Sam new 'Print a recipe on one page' --label design --milestone v1.1 --after 10
at 'yesterday 09:10' tester start 7
at 'yesterday 09:12' developer start 6
at 'yesterday 09:15' designer start 5
at 'yesterday 09:48' developer ask 'May I add a library that reads recipes from web pages?' --issue 6 --kind approval --blocking \
	--why 'Most cooking sites mark up their recipes in the same way. The library is small, free and well maintained; writing our own would take days.'
at 'yesterday 10:05' designer ask 'Which units should a new recipe start with?' --issue 5 --kind decision --blocking \
	--option 'Metric: grams and millilitres, as in the recipes so far' --option 'Cups and spoons: what most American cooks expect' \
	--option 'Ask once: one more question before the first recipe' --recommend 1 \
	--why 'Both can be shown later. This only decides what people see first, and changing it after release would surprise them.'
at 'yesterday 10:20' tester note 7 'Found it: the phone pauses the app. A notification can ring instead.'

orv view --port 0 --no-open >"$tmp/view" &
until address=$(grep -o 'http://[0-9.:]*' "$tmp/view"); do sleep 0.1; done

# firefox_shot NAME WIDTHxHEIGHT turns NAME.html into NAME.png.
firefox_shot() {
	mkdir "$tmp/$1.profile"
	timeout 30 firefox --headless --no-remote --profile "$tmp/$1.profile" --window-size="${2/x/,}" \
		--screenshot "$tmp/$1.png" "file://$tmp/$1.html" >/dev/null 2>&1
}
# shoot NAME THEME PATH takes a page 1080 wide at twice the size, so that it stays sharp.
shoot() {
	curl -fsS -b "orv-theme=$2" "$address$3" | sed "/live.js/d; 0,/type=\"radio\"/s//& checked/
		s#<head>#&<base href=\"$address\"><style>html { zoom: 2 } .sidebar { height: 50vh !important }</style>#" >"$tmp/$1.html"
	firefox_shot "$1" 2160x1660
}
# save NAME FILTER INPUTS... writes a picture with 256 colours, which keeps it small.
save() {
	local name=$1 filter=$2 inputs=()
	shift 2
	for input; do inputs+=(-i "$tmp/$input.png"); done
	ffmpeg -v error -y "${inputs[@]}" -frames:v 1 \
		-filter_complex "$filter,split[a][b];[a]palettegen[p];[b][p]paletteuse=dither=none" "$images/$name.png"
}
# Two at a time, as each Firefox needs a few hundred MB.
shoot overview Ink / & a=$!; shoot board Ink /board & b=$!; wait $a; wait $b
shoot question Ink /questions/q-3 & a=$!; shoot issue Ink /issues/orv-3 & b=$!; wait $a; wait $b
shoot ember Ember / & a=$!; shoot tide Tide / & b=$!; wait $a; wait $b
shoot light Light /

save overview 'crop=2160:1448:0:0' overview
save board 'crop=1648:1072:480:310' board
save question 'crop=1428:1545:480:30' question
save issue 'crop=1648:1250:480:30' issue
# One page in four themes: the sidebar, the middle in two parts, and the right side.
save themes '[0]crop=448:1164:0:0[a];[1]crop=1078:656:448:0[b];[2]crop=1078:508:448:656[c];[3]crop=634:1164:1526:0[d];[b][c]vstack[m];[a][m][d]hstack=3' \
	overview ember tide light

# The picture GitHub shows for shared links; it's uploaded by hand in the repository's settings.
cat >"$tmp/social.html" <<HTML
<!doctype html><meta charset="utf-8"><style>
body { position: relative; width: 1280px; height: 640px; margin: 0; overflow: hidden; background: #121214; color: #e4e4e6; font: 34px/1.35 system-ui, sans-serif; }
div { position: absolute; left: 72px; top: 150px; width: 470px; }
h1 { display: flex; align-items: center; gap: 24px; margin: 0 0 28px; font-size: 92px; line-height: 1; }
h1 img { width: 84px; }
p { margin: 0 0 24px; }
p + p { color: #a2a2a8; font-size: 27px; }
body > img { position: absolute; left: 610px; top: 72px; width: 900px; border: 1px solid #55555c; }
</style><div><h1><img src="$images/../../cmd/orv/web/icon.svg"> orv</h1>
<p>Local-first supervision for projects built by AI agents.</p><p>Agents do the work. You decide.</p></div>
<img src="overview.png">
HTML
firefox_shot social 1280x640
save social null social
[ -z "${KEEP:-}" ] || cp "$tmp"/*.png "$KEEP"
ls -l "$images"
