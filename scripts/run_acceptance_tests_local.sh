#!/bin/bash

# Wrapper script for running acceptance tests locally
# This sets the required CI variables before running the original script

export CI_PROJECT_NAME="${CI_PROJECT_NAME:-hw3-logs}"
export CI_COMMIT_SHA="${CI_COMMIT_SHA:-local}"
export GITLAB_DOCKER_PROXY="${GITLAB_DOCKER_PROXY:-}"

# Run the original acceptance tests script
./scripts/run_acceptance_tests.sh