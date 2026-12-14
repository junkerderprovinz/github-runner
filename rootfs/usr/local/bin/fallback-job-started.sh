#!/bin/bash
# The fallback runner runs this before every job, see
# ACTIONS_RUNNER_HOOK_JOB_STARTED. A job that a fork or an untrusted event
# started fails here, before any of its steps run.
exec /usr/local/bin/github-runner job-started
