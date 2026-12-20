<div align="center">
    <img src="https://img.shields.io/badge/Woofind-v0.20261221.0539-blue?style=square&logo=go&v=1" />
    <img src="https://img.shields.io/badge/Platform-Linux-blue?style=square&logo=linux&v=1" />
    <a href="LICENSE">
        <img src="https://img.shields.io/badge/License-GPL--3.0-blue?style=square&logo=github&v=1" />
    </a>
</div>

# Woofind
Woofind is a CLI toolkit for system exploration, security auditing, and data inspection.

## Features
- Analyze running processes and resource usage.
- Detect misconfigurations and potential risks.
- Decode and analyze encoded data automatically.
- Extract insights from strings (entropy, hashes, metadata).
- Scan files and directories for capabilities, permissions, ownership, and patterns.
- And more features.

## Disclaimer
Please read [disclaimer](.docs/disclaimer.md) before using this tool. <br>
Use this software at your own risk. <br>
The author is not responsible for any damage, data loss, or issues that may result from its use.

## Git History Warning
The commit history in this repository is periodically cleaned up through history rewrites and force pushes. For full details and potential impacts, please read the [git_history_warning](.docs/git_history_warning.md).

## Installation
Quick install:
```bash
git clone https://github.com/Senzdetta/Woofind --depth 1
bash Woofind/install.sh --home $HOME
```
For more detailed installation instructions, see [install](.docs/install.md).

## Usage Example
```bash
woofind --pattern-scan mydir/
woofind --capability /usr/sbin/ 'cap_sys_ptrace:cap_setuid:cap_net_raw' --threads 100
woofind --useraudit --passwd mypasswd --shadow myshadow
woofind --decode susfile.txt --limit unlimit --disable 'rot13:morse'
woofind --owner /usr/bin/ --force
```
And more commands.

## More
For further information, visit: [more](.docs/__more__.md)

<code>Made with ❤ ~love.</code>