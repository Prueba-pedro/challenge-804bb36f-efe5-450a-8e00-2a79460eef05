#!/bin/sh

set -e

if! curl --silent --fail http://localhost:50051/health; then
  exit 1
fi