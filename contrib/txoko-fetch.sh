#!/usr/bin/env bash
# txoko-fetch: your txoko scene, animated, beside fastfetch's or neofetch's
# system info. Plays for a few seconds, then stays on screen like a normal
# fetch. Press any key to skip the animation.
#
# Usage:   txoko-fetch.sh [txoko flags...]      e.g. txoko-fetch.sh --scene island
# In .zshrc or .bashrc:
#   [[ -o interactive ]] && txoko-fetch.sh      # zsh
#   [[ $- == *i* ]] && txoko-fetch.sh           # bash
#
# Settings (environment variables):
#   TXOKO_FETCH_FRAMES  frames to play, 10 per second (default 30 = 3 s; 0 = still)
#   TXOKO_FETCH_SIZE    scene size (default 34x14)
#   TXOKO_FETCH_GAP     spaces between the scene and the info (default 3)
#   TXOKO_FETCH_INFO    command that prints the info (default: fastfetch
#                       --logo none, or neofetch --off)
#
# Works with the bash 3.2 that ships with macOS.

frames=${TXOKO_FETCH_FRAMES:-30}
size=${TXOKO_FETCH_SIZE:-34x14}
gap=$(printf '%*s' "${TXOKO_FETCH_GAP:-3}" '')
width=${size%x*}

# No txoko (or one too old for --art and --frames): a plain fetch instead.
plain_fetch() {
  if command -v fastfetch >/dev/null 2>&1; then exec fastfetch; fi
  if command -v neofetch >/dev/null 2>&1; then exec neofetch; fi
  exit 0
}
command -v txoko >/dev/null 2>&1 || plain_fetch

# ----------------------------
# System info, cached: fetch tools take up to half a second, so the cache
# is shown right away and refreshed in the background for next time.
# ----------------------------
info_cmd() {
  if [[ -n "$TXOKO_FETCH_INFO" ]]; then
    eval "$TXOKO_FETCH_INFO"
  elif command -v fastfetch >/dev/null 2>&1; then
    fastfetch --logo none
  elif command -v neofetch >/dev/null 2>&1; then
    neofetch --off
  fi
}
cache="${XDG_CACHE_HOME:-$HOME/.cache}/txoko-fetch.info"
mkdir -p "${cache%/*}"
if [[ ! -s "$cache" ]]; then
  info_cmd >"$cache" 2>/dev/null
else
  (info_cmd >"$cache.tmp" 2>/dev/null && mv "$cache.tmp" "$cache") &
fi

# Fetch tools hide the cursor and turn off line wrapping while they print;
# this script handles the cursor itself, so those codes are dropped.
info=()
while IFS= read -r line; do
  info+=("$line")
done < <(sed $'s/\x1b\\[?25[lh]//g; s/\x1b\\[?7[lh]//g' "$cache")
# Drop the blank lines they leave at the end (but keep a row of color
# blocks, which is spaces on colored backgrounds).
is_blank() {
  [[ "$1" != *$'\e['4[0-7]m* && "$1" != *$'\e[48;'* ]] &&
    [[ -z "$(printf '%s' "$1" | sed $'s/\x1b\\[[0-9;?]*[a-zA-Z]//g; s/[[:space:]]//g')" ]]
}
while ((${#info[@]})) && is_blank "${info[${#info[@]}-1]}"; do
  unset 'info[${#info[@]}-1]'
done

# ----------------------------
# The scene: every frame in one call, so they all share the same moon.
# ----------------------------
animate=1
if [[ ! -t 1 ]] || ((frames <= 1)); then
  animate=0
  frames=1
fi
art_frames=()
while IFS= read -r -d $'\f' frame; do
  art_frames+=("$frame")
done < <(txoko --once --art --frames "$frames" --size "$size" "$@" 2>/dev/null && printf '\f')
((${#art_frames[@]})) || plain_fetch

# One frame beside the info: as many rows as the taller of the two.
blank=$(printf '%*s' "$width" '')
draw() {
  local art=() line i rows
  while IFS= read -r line; do art+=("$line"); done <<<"$1"
  rows=${#art[@]}
  ((${#info[@]} > rows)) && rows=${#info[@]}
  for ((i = 0; i < rows; i++)); do
    printf '%s%s%s\033[0m\033[K\n' "${art[i]:-$blank}" "$gap" "${info[i]}"
  done
  height=$rows
}

if ((!animate)); then
  draw "${art_frames[0]}"
  exit 0
fi

# Play the frames in place, then leave the last one on screen.
# Waiting: the terminal is set to give up a read after 0.1 s (stty time 1),
# so each wait doubles as "has a key been pressed?". It works in any bash,
# where `read -t 0.1` needs bash 4.
saved_stty=
if [[ -t 0 ]]; then
  saved_stty=$(stty -g 2>/dev/null)
  stty -echo -icanon min 0 time 1 2>/dev/null || saved_stty=
fi
restore() {
  printf '\033[?25h'
  [[ -n "$saved_stty" ]] && stty "$saved_stty" 2>/dev/null
}
trap restore EXIT
trap 'exit 130' INT TERM
printf '\033[?25l'
draw "${art_frames[0]}"
for ((n = 1; n < ${#art_frames[@]}; n++)); do
  if [[ -n "$saved_stty" ]]; then
    # Any key skips to the end (and isn't left behind for the prompt).
    [[ -n "$(dd bs=1 count=1 2>/dev/null)" ]] && break
  else
    sleep 0.1
  fi
  printf '\033[%dA' "$height"
  draw "${art_frames[n]}"
done
