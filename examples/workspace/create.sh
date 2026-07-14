#!/bin/bash
set -x

http -v localhost:8080/delivery-manager/v1/workspaces < w.json
