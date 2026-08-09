#!/usr/bin/env bash
set -euo pipefail

BARE_REPO="$(pwd)/gitlab-sample.git"
WORK_DIR="$(mktemp -d)"

trap 'rm -rf "$WORK_DIR"' EXIT

git init "$WORK_DIR"
cd "$WORK_DIR"
git config user.email "sample@example.com"
git config user.name "Sample"

# in the repo creates initial empty commit
git commit --allow-empty -m "initial commit"
INITIAL=$(git rev-parse HEAD)

# create branches develop and master from the initial commit
# use -B to create or reset each branch regardless of the default branch name
git checkout -B master "$INITIAL"
git checkout -B develop "$INITIAL"
git checkout master

# tag develop branch with tag 1.0.0
git tag 1.0.0 develop

# create a topic named odontolabis-leuthneri from master,
# add a small arbitrary file to it, commit it with some short message
git checkout -b odontolabis-leuthneri master
echo "Odontolabis leuthneri is a species of stag beetle." > beetle.txt
git add beetle.txt
git commit -m "add beetle fact file"

# create a topic named lucanus-cervus from master,
# create an empty commit at it with some short message
git checkout -b lucanus-cervus master
git commit --allow-empty -m "placeholder for lucanus cervus work"

# merge topic odontolabis-leuthneri to master
git checkout master
git merge --no-ff odontolabis-leuthneri -m "Merge branch 'odontolabis-leuthneri'

    See merge request b2btmcz/gts-ocp!408
"

# merge topic lucanus-cervus to master
git merge --no-ff lucanus-cervus -m "Merge branch 'lucanus-cervus'

    See merge request b2btmcz/gts-ocp!410
"

# clone the working repo as a bare repo into gitlab-sample.git
git clone --bare "$WORK_DIR" "$BARE_REPO"

echo "Created $BARE_REPO"
echo "Branches:"
git -C "$BARE_REPO" branch -a
echo "Tags:"
git -C "$BARE_REPO" tag
