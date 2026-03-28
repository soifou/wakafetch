<div align="center">
  <h1>Wakafetch</h1>
  <table>
    <tr>
      <td><img src="assets/base.jpg" alt="Screenshot 1" width="850">
        </td>
      <td>
        <img src="assets/full.jpg" alt="Screenshot 3" width="400">
        <img src="assets/heatmap.jpg" alt="Screenshot 2" width="400">
    </td>
    </tr>
  </table>
</div>

A command-line tool to fetch and display your coding stats from WakaTime or Wakapi, right in your terminal.

-----

## ✨ Features
- **Quick Stats**: Get a summary of your coding activity for various time ranges (using `--range` or `--days`)
- **Deep Dive**: Use the `--full` flag to see everything: languages, projects, editors, OSs, and more.
- **Daily Breakdown**: The `--daily` flag gives you a clean table of your day-to-day grind.
- **Activity Heatmap**: Visualize your coding frequency with a GitHub-style heatmap using the `--heatmap` flag.
- **Waka-Agnostic**: Works flawlessly with both the official [WakaTime](https://wakatime.com) API and [Wakapi](https://github.com/muety/wakapi)
- **Zero-Config Friendly**: Automatically reads your API key from the standard `~/.wakatime.cfg` file. You can also override it with a flag

-----

## 🚀 Installation

### With Nix Flake

<details>
<summary>Click to expand flake configuration</summary>

```nix
# flake.nix
{
    inputs = {
        nixpkgs-unstable.url = "nixpkgs/nixos-unstable";
        wakafetch = {
            url = "github:sahaj-b/wakafetch";
            inputs.nixpkgs.follows = "nixpkgs-unstable";
        };
    };

    outputs = inputs@{self,  nixpkgs-unstable, ... }:
        let
            system = "x86_64-linux";

            overlay = final: prev: {
                wakafetch = inputs.wakafetch.packages.${system}.default;
            };

            pkgs = import nixpkgs-unstable {
                inherit system;
                overlays = [ overlay ];
            };

        in {
            homeConfigurations.my-user = home-manager.lib.homeManagerConfiguration {
                inherit pkgs;
                modules = [
                    {
                        home.username = "my-user";
                        home.homeDirectory = "/home/my-user";

                        home.packages = [
                            pkgs.wakafetch
                        ];
                    }
                ];
            };
        };
}
```

</details>

### From Arch User Repository (AUR)

AUR package: [wakafetch-git](https://aur.archlinux.org/packages/wakafetch-git)
```bash
yay -S wakafetch-git
# or any other AUR helper
```

### With Go

It'll install the binary into your `$GOPATH/bin` or `$GOBIN`
```bash
go install github.com/sahaj-b/wakafetch@latest
```

### From Source

```bash
git clone https://github.com/sahaj-b/wakafetch.git
cd wakafetch
go build
./wakafetch --help
```

-----

## 🔧 Configuration

To retrieve your coding statistics, `wakafetch` first searches for the `.wakatime.cfg` configuration file, defaulting to `~/.wakatime.cfg`. If the `WAKATIME_HOME` environment variable is defined, it will instead use the `.wakatime.cfg` file found in that specified directory.

The config file should look like this:

```ini
[settings]
api_url = https://wakatime.com/api # Optional: for Wakapi: https://wakapi.dev/api, or your self hosted instance URL
# Get your API key from your WakaTime/Wakapi settings page.
api_key = your-super-secret-api-key
# Or if you use a vault to store the key, e.g. using pass
api_key_vault_cmd = pass your-super-secret-api-key
```

> [!NOTE]
> This config is already set up if you installed WakaTime extension for your editor.

For more information about the structure of the `.wakatime.cfg` configuration file, please refer to [this link]([https://github.com/wakatime/wakatime-cli/blob/develop/USAGE.md]).

-----

## 💡 Usage

Just run the command. The default view shows your stats for the last 7 days.
```bash
wakafetch
```

For a full list of commands and options, run with the help flag.
```bash
wakafetch --help
```
```
Usage: wakafetch [options]
Options:
  -r, --range <string>      Range of data to fetch (today/7d/30d/6m/1y/all) (default: 7d)
  -d, --days <int>          Number of days to fetch data for (overrides --range)
  -f, --full                Display full statistics
  -D, --daily               Display daily breakdown
  -H, --heatmap             Display heatmap of daily activity
  -k, --api-key <string>    Your WakaTime/Wakapi API key (overrides config)
  -n, --no-colors           Disable colored output
  -j, --json                Output data in JSON format
  -h, --help                Display help information
```

-----

## Examples

Here are a few ways to use it:

**1. Default view (last 7 days)**
```bash
wakafetch
```

**2. See stats for the last 30 days**
```bash
wakafetch --range 30d
```

**3. Get the full, detailed stats for the last year**
```bash
wakafetch -r 1y -f
```

**4. Check your stats for the last 100 days**
```bash
wakafetch --days 100
```

**5. Get a daily breakdown table for the last 2 weeks**
```bash
wakafetch --days 14 --daily
```

**6. Show just the activity heatmap for the last month**
```bash
wakafetch -r 30d -H
```
-----

## 📜 License
This project is licensed under the MIT License.
