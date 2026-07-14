#!/bin/bash
# This script assumes you have valid .edgerc credentials and appropriate grants.

set -x 
set -e


(cd shared && terraform apply)
read

(cd team-a && terraform apply)
read

(cd team-b && terraform apply)
read

(cd prod && terraform apply)
read

(cd staging-activation && terraform apply)
read

(cd prod-activation && terraform apply)
