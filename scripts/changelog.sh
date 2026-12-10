#!/bin/sh
#
# Copyright IBM Corp. All Rights Reserved.
# Copyright MapleAI and contributors. All rights reserved.
#
# SPDX-License-Identifier: Apache-2.0
#

cat > CHANGELOG.new << EOF
## "${2}"

$(git log "$1..HEAD"  --oneline | grep -v Merge | sed -e "s/\([0-9|a-z]*\)/* \[\1\](https:\/\/github.com\/mapleaiorg\/fabric\/commit\/\1)/")

EOF
cat CHANGELOG.md >> CHANGELOG.new
mv -f CHANGELOG.new CHANGELOG.md
