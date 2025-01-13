#!/usr/bin/env sh

cat | cgmlst-tree > /dev/null
fastme -i matrix.txt -m B -n B > /dev/null
cat matrix.txt_fastme_tree.nwk | python wrap_output.py