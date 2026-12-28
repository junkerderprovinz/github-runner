<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/banner-dark.png">
  <img src=".github/assets/banner.png" alt="GitHub-Runner" width="100%">
</picture>

<p align="center">
  <a href="https://github.com/junkerderprovinz/github-runner/actions/workflows/build.yml"><img src="https://img.shields.io/github/actions/workflow/status/junkerderprovinz/github-runner/build.yml?branch=main&label=Build&style=for-the-badge&logo=githubactions&logoColor=white" alt="Build" height="36"></a>&nbsp;
  <a href="https://github.com/myoung34/docker-github-actions-runner"><img src="https://img.shields.io/badge/Upstream-myoung34-db61a2?style=for-the-badge&logo=docker&logoColor=white" alt="Upstream myoung34/github-runner" height="36"></a>&nbsp;
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-GPL--3.0-yellow?style=for-the-badge&logo=gnu&logoColor=white" alt="License" height="36"></a>
</p>

<p align="center">
Self-hosted <b>GitHub Actions runners</b> for several repositories in <b>one container</b>.
A personal GitHub account can attach a runner to a single repository only, so the
usual images need one container per repository. This one starts a runner for every
repository you add, shows them all in a web interface, and removes them from GitHub
again when it stops.
</p>

<br>

<p><a id="table-of-contents" href="#table-of-contents"><picture><source media="(prefers-color-scheme: dark)" srcset=".github/assets/sections/table-of-contents-dark.svg"><img src=".github/assets/sections/table-of-contents.svg" alt="Table of Contents" width="100%"></picture></a></p>

1. [Download](#1-download)
2. [Support](#2-support)
3. [What it looks like](#3-what-it-looks-like)
4. [What it does](#4-what-it-does)
5. [Getting started](#5-getting-started)
6. [How AI is used here](#6-how-ai-is-used-here)

<br>

<p><a id="1-download" href="#1-download"><picture><source media="(prefers-color-scheme: dark)" srcset=".github/assets/sections/1-download-dark.svg"><img src=".github/assets/sections/1-download.svg" alt="1. Download" width="100%"></picture></a></p>

<!-- download-buttons: written by scripts/gen_download_buttons.py -->
<p align="center">
  <picture><source media="(prefers-color-scheme: dark)" srcset=".github/assets/sections/group-server-dark.svg"><img src=".github/assets/sections/group-server.svg" alt="Server" width="100%"></picture>
</p>
<p align="center">
  <a href="https://ca.unraid.net/apps?q=github-runner"><img src="https://raw.githubusercontent.com/junkerderprovinz/github-runner/main/.github/assets/download-buttons/buttons.svg?v=07f8d032ef98#svgView(viewBox(-23.082,-20.153,888.064,285.606))" alt="Install from Unraid&#x27;s Community Applications" width="168.773" height="54.278"></a>
  <a href="https://mos-official.net/apps.html?search=GitHub-Runner"><img src="https://raw.githubusercontent.com/junkerderprovinz/github-runner/main/.github/assets/download-buttons/buttons.svg?v=07f8d032ef98#svgView(viewBox(890.918,-20.153,888.064,285.606))" alt="Install from the MOS Hub" width="168.773" height="54.278"></a>
  <a href="https://github.com/junkerderprovinz/zimaos-apps#install"><img src="https://raw.githubusercontent.com/junkerderprovinz/github-runner/main/.github/assets/download-buttons/buttons.svg?v=07f8d032ef98#svgView(viewBox(1804.918,-20.153,888.064,285.606))" alt="Install from the ZimaOS and CasaOS store" width="168.773" height="54.278"></a>
  <a href="https://github.com/junkerderprovinz/umbrel-apps#install"><img src="https://raw.githubusercontent.com/junkerderprovinz/github-runner/main/.github/assets/download-buttons/buttons.svg?v=07f8d032ef98#svgView(viewBox(2718.918,-20.153,888.064,285.606))" alt="Install from the umbrelOS community app store" width="168.773" height="54.278"></a>
  <br>
  <a href="https://github.com/junkerderprovinz/truenas-apps#github-runner"><img src="https://raw.githubusercontent.com/junkerderprovinz/github-runner/main/.github/assets/download-buttons/buttons.svg?v=07f8d032ef98#svgView(viewBox(3632.918,-20.153,888.064,285.606))" alt="Install on TrueNAS with a ready-made YAML file" width="168.773" height="54.278"></a>
  <a href="#synology"><img src="https://raw.githubusercontent.com/junkerderprovinz/github-runner/main/.github/assets/download-buttons/buttons.svg?v=07f8d032ef98#svgView(viewBox(4546.918,-20.153,888.064,285.606))" alt="Run it on a Synology NAS" width="168.773" height="54.278"></a>
  <a href="#qnap"><img src="https://raw.githubusercontent.com/junkerderprovinz/github-runner/main/.github/assets/download-buttons/buttons.svg?v=07f8d032ef98#svgView(viewBox(5460.918,-20.153,888.064,285.606))" alt="Run it on a QNAP NAS" width="168.773" height="54.278"></a>
  <a href="#ugreen"><img src="https://raw.githubusercontent.com/junkerderprovinz/github-runner/main/.github/assets/download-buttons/buttons.svg?v=07f8d032ef98#svgView(viewBox(6374.918,-20.153,888.064,285.606))" alt="Run it on a UGREEN NAS" width="168.773" height="54.278"></a>
  <br>
  <a href="https://raw.githubusercontent.com/junkerderprovinz/github-runner/main/compose.yaml"><img src="https://raw.githubusercontent.com/junkerderprovinz/github-runner/main/.github/assets/download-buttons/buttons.svg?v=07f8d032ef98#svgView(viewBox(7288.918,-20.153,888.064,285.606))" alt="Download the docker-compose file" width="168.773" height="54.278"></a>
  <a href="https://github.com/junkerderprovinz/github-runner/releases/latest"><img src="https://raw.githubusercontent.com/junkerderprovinz/github-runner/main/.github/assets/download-buttons/buttons.svg?v=07f8d032ef98#svgView(viewBox(8202.918,-20.153,888.064,285.606))" alt="Download the source archive" width="168.773" height="54.278"></a>
</p>
<!-- /download-buttons -->

<br>

<p><a id="2-support" href="#2-support"><picture><source media="(prefers-color-scheme: dark)" srcset=".github/assets/sections/2-support-dark.svg"><img src=".github/assets/sections/2-support.svg" alt="2. Support" width="100%"></picture></a></p>

<p align="center">
A one-knight job: I build it, keep it running, work through the issues and add what people ask for, until nothing is missing. It is free, with no accounts, no telemetry, no ads and no paid tier. No asterisk anywhere. Nothing readable ever leaves your own walls. Forged on evenings and weekends, with heart and stubbornness.
</p>

<p align="center">
If it has earned a place on your server or computer, toss a coin to your knight: it helps cover the costs and keeps the project alive. It also makes this knight's heart beat a little faster. Three ways below, whichever suits you.
</p>

<!-- give-buttons: written by scripts/gen_download_buttons.py -->
<p align="center">
  <a href="https://buymeacoffee.com/junkerderprovinz"><img src="https://raw.githubusercontent.com/junkerderprovinz/github-runner/main/.github/assets/download-buttons/buttons.svg?v=07f8d032ef98#svgView(viewBox(9116.918,-20.153,888.064,285.606))" alt="Buy me a coffee" width="168.773" height="54.278"></a>
  <a href="https://www.paypal.com/donate/?hosted_button_id=76FVV52TKXTUS"><img src="https://raw.githubusercontent.com/junkerderprovinz/github-runner/main/.github/assets/download-buttons/buttons.svg?v=07f8d032ef98#svgView(viewBox(10030.918,-20.153,888.064,285.606))" alt="PayPal" width="168.773" height="54.278"></a>
  <a href="https://junkerderprovinz.github.io/junkerderprovinz/"><img src="https://raw.githubusercontent.com/junkerderprovinz/github-runner/main/.github/assets/download-buttons/buttons.svg?v=07f8d032ef98#svgView(viewBox(10944.918,-20.153,888.064,285.606))" alt="Donate with crypto" width="168.773" height="54.278"></a>
</p>
<!-- /give-buttons -->

<br>

<p><a id="3-what-it-looks-like" href="#3-what-it-looks-like"><picture><source media="(prefers-color-scheme: dark)" srcset=".github/assets/sections/3-what-it-looks-like-dark.svg"><img src=".github/assets/sections/3-what-it-looks-like.svg" alt="3. What it looks like" width="100%"></picture></a></p>

The repository names in these pictures are made up.

<p align="center">
  <picture><source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/junkerderprovinz/github-runner/main/.github/assets/screenshots/github-runner-2.png"><img src="https://raw.githubusercontent.com/junkerderprovinz/github-runner/main/.github/assets/screenshots/github-runner-2-light.png" alt="The web interface of GitHub-Runner with two runners at work, one online and one repository whose token was refused, above a timeline of the last two hours" width="100%"></picture><br>
  Every repository has its own line, with the running job on top and the last two hours below.
</p>

<br><br>

<p align="center">
  <picture><source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/junkerderprovinz/github-runner/main/.github/assets/screenshots/github-runner-1.png"><img src="https://raw.githubusercontent.com/junkerderprovinz/github-runner/main/.github/assets/screenshots/github-runner-1-light.png" alt="The container log of GitHub-Runner with four repositories registered and connected, two jobs started and one finished" width="100%"></picture><br>
  Each repository gets its own runner, and the container log tells you when it is ready for jobs.
</p>

<br>

<p><a id="4-what-it-does" href="#4-what-it-does"><picture><source media="(prefers-color-scheme: dark)" srcset=".github/assets/sections/4-what-it-does-dark.svg"><img src=".github/assets/sections/4-what-it-does.svg" alt="4. What it does" width="100%"></picture></a></p>

- **One container, many repositories.** Add them in the web interface and each one gets its own runner. On a personal account that is the only way to share a machine between repositories, short of moving them into an organization.
- **A web interface.** Port 8080 shows every repository as a line: waiting for jobs, running one, restarting or refused. The jobs of the last two hours sit on it as stops, and each repository has its live log and the jobs of the last two days. The header shows how much memory the container uses and how much it may use. You add or remove repositories there, restart a runner, replace the token or change the labels, and the container keeps running.
- **Clean up on stop.** Stopping the container removes every runner from GitHub, so the Actions settings of your repositories never fill up with offline leftovers. Starting it registers them again.
- **One bad entry does not stop the rest.** A repository the token cannot reach is reported in the log and the web interface, with the answer GitHub gave (401, 403 or 404), and tried again every five minutes, while the others keep running.
- **Clear messages.** A missing token or an empty list keeps the container waiting with one line in the log that says what is missing. Fill it in on the web interface.
- **A password if you want one.** Nothing is locked until you set a password in the settings. After that the page asks for it, and each wrong try in a row is answered a little later, up to ten seconds, while the right password always gets through.
- **Docker in your jobs.** Mount the Docker socket and the runners can build images and start containers, as in GitHub's own runners.
- **Root or not.** The runners run as root by default, like the upstream image. With `RUN_AS_ROOT=false` they run as the unprivileged `runner` user. `RUN_AS_ROOT=false` does not keep jobs away from the token: like the upstream image, the `runner` user may use sudo without a password, and with the Docker socket mapped it controls the host's Docker as well. Only run workflows you trust.
- **Android emulators.** Pass `/dev/kvm` to the container and the emulator for instrumented tests runs with hardware acceleration, also as the `runner` user and without privileged mode.
- **A fallback for public repositories.** GitHub runs at most 20 jobs at a time for a personal account. While they are all taken, the Linux jobs of the public repositories you list come to this server instead, one at a time, and only those that a push, a release, a manual or scheduled run or a pull request from a branch of the same repository started. They run without Docker.
- **Healthy means listening.** The health check turns red as soon as one of the listed repositories has no runner waiting for jobs.
- **Built on [myoung34/github-runner](https://github.com/myoung34/docker-github-actions-runner).** The runner, its tools and its updates come from there. This image adds the service that runs several of them and the web interface.

<br>

<p><a id="5-getting-started" href="#5-getting-started"><picture><source media="(prefers-color-scheme: dark)" srcset=".github/assets/sections/5-getting-started-dark.svg"><img src=".github/assets/sections/5-getting-started.svg" alt="5. Getting started" width="100%"></picture></a></p>

You need a personal access token that may manage runners in every repository you list:

- **Fine-grained token:** repository access to those repositories, permission **Administration: Read and write**. The [fallback](#fallback-for-public-repositories) also needs **Variables: Read and write** and **Actions: Read** on its repositories.
- **Classic token:** the `repo` scope.

On Unraid, install GitHub-Runner from [Community Applications](https://ca.unraid.net/apps?q=github-runner) and open its WebUI. Anywhere else, one container is enough:

```sh
docker run -d --name github-runner \
  -p 8080:8080 \
  -v /srv/github-runner:/config \
  -v /var/run/docker.sock:/var/run/docker.sock \
  --stop-timeout 60 \
  junkerderprovinz/github-runner:latest
```

Open `http://your-server:8080`, paste the token under **Settings** and add your repositories. Then point a workflow at them with `runs-on: self-hosted`. Each runner shows up under **Settings → Actions → Runners** of its repository, named `GitHub-Runner`.

The settings live in `/config/config.json`, next to the job history. On the very first start the variables below fill that file, so an install from before the web interface keeps its token and repositories. After that the web interface is where you change them, and the variables are only read again in two cases. A new `ACCESS_TOKEN` in the container settings replaces the saved token at the next start, and a token you replaced in the web interface stays until that variable changes again. Repositories that are new in `RUNNER_REPOS` are added at the next start, while one you take out of the list keeps its runner until you remove it in the web interface. Changing any other variable later does nothing, and the log says so.

| Variable | Default | What it does |
| --- | --- | --- |
| `ACCESS_TOKEN` | | Personal access token, see above. You can paste it in the web interface instead. |
| `RUNNER_REPOS` | | Repositories as `owner/name`, separated by spaces or commas. New entries are added at the next start. |
| `REPO_OWNER` | | Owner for entries written without one, so `RUNNER_REPOS=website backend` works. |
| `RUNNER_NAME` | `GitHub-Runner` | Name of the runner in every repository. |
| `LABELS` | `self-hosted` | Extra labels, comma-separated. |
| `NO_DEFAULT_LABELS` | `false` | `true` drops GitHub's default labels `self-hosted`, `Linux` and `X64`. |
| `RUN_AS_ROOT` | `true` | `false` runs the runners as the `runner` user. |
| `DEREGISTER_ON_STOP` | `true` | `false` keeps the runners registered while the container is stopped. |
| `RETRY_SECONDS` | `300` | How long to wait before trying a repository again that failed. |
| `WEBUI_PORT` | `8080` | Port of the web interface inside the container. |
| `FALLBACK_REPOS` | | Public repositories for the [fallback](#fallback-for-public-repositories), written like `RUNNER_REPOS`. Empty turns it off. |
| `FALLBACK_LABEL` | `fallback` | Label of the fallback runner, and the value the variable gets. |
| `FALLBACK_VARIABLE` | `CI_RUNNER` | Name of the Actions variable set in those repositories. |
| `FALLBACK_BUSY` | `18` | How many jobs at once on GitHub's runners count as full. |
| `FALLBACK_WAIT` | `120` | How many seconds a job may wait for one of GitHub's runners. |

The `FALLBACK_` variables are read at every start and never saved, so the container settings are where you change them.

Give the container a minute to stop (`--stop-timeout 60`, already set in the Unraid template). Removing the runners takes a moment per repository, and Docker's default of ten seconds can cut that short with many of them.

A self-hosted runner runs whatever the workflow in that repository tells it to. Use it for your own repositories, not for public ones where strangers can open pull requests. The fallback below is the one exception, because it only takes jobs that someone with write access started.

The web interface has no password until you set one under **Settings → Security**, so anyone who can reach port 8080 can use it, under any address. Keep the port inside your home network, or set a password before you put it behind a reverse proxy with a public domain. Only a hash of the password is stored, and the token never leaves the container: the page shows its last four characters and nothing more.

Forgot the password? Click **Forgot password?** on the sign-in page. GitHub-Runner writes a code to its container log (on Unraid: Docker tab, the GitHub-Runner icon, **Logs**) that is valid for 10 minutes. Type it in with a new password, and every other session ends. Anyone who can read the container log can reset the password this way: root on the server, a log viewer such as Dozzle, any container with the Docker socket (read-only is enough) and any tool that forwards container logs.

### Android emulators

Add `--device /dev/kvm` to the command above. On Unraid, click **Add another Path, Port, Variable, Label or Device**, pick **Device** and enter `/dev/kvm`. At every start the `runner` user joins the group that owns the device, so the emulator works with `RUN_AS_ROOT=false` as well. The image already has the libraries the emulator needs, so a job only has to install the emulator itself, with `sdkmanager emulator` or `android-actions/setup-android`.

The work folders and the home folder live inside the container and are gone whenever it is recreated, as on every update. Keep the Android SDK and the Gradle caches in a folder of your own and point the tools at it:

```sh
  -v /srv/github-runner/cache:/cache \
  -e ANDROID_HOME=/cache/android-sdk \
  -e ANDROID_SDK_ROOT=/cache/android-sdk \
  -e GRADLE_USER_HOME=/cache/gradle \
  -e ANDROID_USER_HOME=/cache/android \
```

The jobs see these variables, so `sdkmanager`, `android-actions/setup-android` and Gradle install into that folder once and find everything there on the next run. `ANDROID_USER_HOME` keeps the emulators you create (the AVDs) there as well. With `RUN_AS_ROOT=false`, GitHub-Runner gives `/cache` to the `runner` user before a runner starts, so a new folder needs no `chown`. It only touches `/cache`: `/config`, which holds the token, stays root's.

### Fallback for public repositories

GitHub runs at most 20 jobs at a time for a personal account, across all its repositories. A release or a wave of dependency updates fills them quickly, and the rest wait in the queue. The fallback lends this server to your public repositories while that lasts.

Every two and a half minutes GitHub-Runner looks at the runs of the repositories in `FALLBACK_REPOS`. Once 18 jobs run on GitHub's runners, or one has waited there for more than two minutes, it sets the Actions variable `CI_RUNNER` in each of these repositories to the fallback label. When fewer than 15 run and none waits that long, it deletes the variable again. Stopping the container deletes it as well, and so does the first look after a start, in case the container crashed.

A workflow sends a job to the fallback by reading the variable in `runs-on`:

```yaml
jobs:
  test:
    runs-on: ${{ (contains(fromJSON('["push", "release", "workflow_dispatch", "schedule"]'), github.event_name) || github.event_name == 'pull_request' && github.event.pull_request.head.repo.full_name == github.repository) && vars.CI_RUNNER || 'ubuntu-latest' }}
```

Without the variable, and for any other event, the job runs on `ubuntu-latest` as before. Fallback jobs have far fewer tools than GitHub's runners: git, gh, jq, curl, Node 18, Python 3, make, gcc, file and php are there, and anything else comes from a `setup-` action. They have no Docker, so workflows that need it, through `docker`, `container:` or `services:`, leave `runs-on` as it is. The same goes for jobs that need Windows, macOS or ARM.

A job with the fallback label gets a just-in-time runner, registered for its repository alone and removed by GitHub once the job is done. One runs at a time, on a fresh copy of the runner, at the lowest CPU priority and on four of the host's cores, so a test runner that starts a worker per core stays small. It runs as the user `fallback`, which has no sudo, cannot reach the Docker socket, the cache, `/config` or the other runners, and sees none of the container's variables. When a job ends, every process it started is stopped, and the next job gets an empty home folder and an empty temp folder. Caches in the home folder, such as npm's or Go's, start empty each time unless the workflow restores them with `actions/cache`. The next job waits for the running one, and once two jobs are waiting, new ones stay on GitHub even while GitHub is full. A runner that has no job after five minutes is stopped and removed. The **Lines** page shows where new jobs go, how busy GitHub is and what the fallback runner is doing.

Pull requests from forks never run here. The `runs-on` line above keeps them on GitHub, GitHub-Runner starts no runner for them, and a hook fails a job before its first step unless a push, a release, a manual or scheduled run or a pull request from a branch of the same repository started it. That keeps out `pull_request_target`, comments and `workflow_run` as well.

Each look costs two requests per repository and one per run that is queued or in progress. GitHub does not count an answer that has not changed against the rate limit, so a quiet account costs almost nothing. If fewer than 500 requests are left, GitHub-Runner stops looking until the limit resets.

### Other Docker hosts

[compose.yaml](compose.yaml) runs GitHub-Runner on any Linux server with Docker. Put it in a folder of its own, fill in the token and the repositories, and start it with `docker compose up -d`.

- **Synology:** see [Synology](#synology) below.
- **QNAP:** see [QNAP](#qnap) below.
- **UGREEN:** see [UGREEN](#ugreen) below.
- **Proxmox:** run it in a VM or an LXC container that has Docker.
- **MOS:** install GitHub-Runner from the [MOS Hub](https://mos-official.net/apps.html?search=GitHub-Runner).
- **ZimaOS and CasaOS:** add the [community store](https://github.com/junkerderprovinz/zimaos-apps#install) and install GitHub-Runner from it.
- **umbrelOS:** add the [community app store](https://github.com/junkerderprovinz/umbrel-apps#install) and install GitHub-Runner from it.

### Synology

In Container Manager (DSM 7.2 or newer), open **Project** and click **Create**. Pick a folder for GitHub-Runner and upload [compose.yaml](compose.yaml). Container Manager does not create missing folders, so create the ones the file names under `volumes` in File Station first.

### QNAP

In Container Station, open **Applications** and click **Create**. Paste [compose.yaml](compose.yaml) and point the folders under `volumes` at a share, for example `/share/Container/github-runner`.

### UGREEN

In the Docker app of UGOS Pro, open **Project** and click **Create**. Pick a folder for GitHub-Runner and paste [compose.yaml](compose.yaml).

<sub>The Synology logo is a trademark of Synology Inc. and the QNAP logo a trademark of QNAP Systems, Inc., both registered in Taiwan and other regions.</sub>

<br>

<p><a id="6-how-ai-is-used-here" href="#6-how-ai-is-used-here"><picture><source media="(prefers-color-scheme: dark)" srcset=".github/assets/sections/6-how-ai-is-used-here-dark.svg"><img src=".github/assets/sections/6-how-ai-is-used-here.svg" alt="6. How AI is used here" width="100%"></picture></a></p>

One knight builds this, and AI is one of the tools I work with, the same way I work with an editor or a compiler. It helps me write code and documentation and it checks my work, and that saves me a good many evenings. It does not make the decisions, though. I read and understand everything before it ships, and if something here breaks, that is on me and not on the tool.

You do not have to take my word for it. The code is open and every release note is written by hand. The issue tracker shows how problems actually get handled, including the ones I got wrong the first time. If you find something that is not right, open an issue and I will look at it.

<br>

Questions, bugs, ideas or feature requests? Please [open a GitHub issue](https://github.com/junkerderprovinz/github-runner/issues).

<sub>The runner image is made by myoung34 and the GitHub Actions runner by GitHub. Both ship here unmodified. GitHub and the Octocat are trademarks of GitHub, Inc. This project is not affiliated with GitHub.</sub>
