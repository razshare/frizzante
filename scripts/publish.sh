#!/usr/bin/env bash
VERSION=$(< version.txt)
git tag "$VERSION" && \
git push origin --tags