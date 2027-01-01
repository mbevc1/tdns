# Changelog

## [0.9.1](https://github.com/mbevc1/tdns/compare/v0.9.0...v0.9.1) (2027-01-01)


### Bug Fixes

* restore emoji in the insecure mode warning ([7e9de94](https://github.com/mbevc1/tdns/commit/7e9de94be99f52d1f5f5cc9b94210a21588c0dda))
* restore emoji in the insecure mode warning ([67a815a](https://github.com/mbevc1/tdns/commit/67a815a7e76ad31f4228bcb8367198e851d60474))

## [0.9.0](https://github.com/mbevc1/tdns/compare/v0.8.3...v0.9.0) (2027-01-01)


### Features

* support bypassing CA check on self signed certificates ([7869143](https://github.com/mbevc1/tdns/commit/786914301b01d711ac540ed23b4199403badcf21))
* Support bypassing CA check on self signed certificates ([df363c7](https://github.com/mbevc1/tdns/commit/df363c7e6e0623c1ac29e5829589bf8c5e59f018))
* warn when TLS certificate verification is disabled ([0ad472c](https://github.com/mbevc1/tdns/commit/0ad472c403837914025b041d2807fb66da72bf66))
* warn when TLS certificate verification is disabled ([95001ac](https://github.com/mbevc1/tdns/commit/95001ac46b63ef8c5ff928497995beaf58b21c84))


### Bug Fixes

* drop emoji from the insecure mode warning ([825079b](https://github.com/mbevc1/tdns/commit/825079bc7c3f3a585dbe77f89c8fdc1a87302ca9))

## [0.8.3](https://github.com/mbevc1/tdns/compare/v0.8.2...v0.8.3) (2026-11-17)


### Miscellaneous Chores

* release 0.8.3 ([3063d6d](https://github.com/mbevc1/tdns/commit/3063d6db5a991507193088424ce5a7e50b1cb3b6))

## [0.8.2](https://github.com/mbevc1/tdns/compare/v0.8.1...v0.8.2) (2026-09-15)


### Miscellaneous Chores

* release 0.8.2 ([d15b5a7](https://github.com/mbevc1/tdns/commit/d15b5a7bc06cce02faccb86ff08b9e03313db71a))

## [0.8.1](https://github.com/mbevc1/tdns/compare/v0.8.0...v0.8.1) (2026-08-20)


### Bug Fixes

* **list:** warn when filtering paginated results needs a newer server ([03c6485](https://github.com/mbevc1/tdns/commit/03c648559c8a4c22e40cdeb2c53c9fba280aec0d))

## [0.8.0](https://github.com/mbevc1/tdns/compare/v0.7.1...v0.8.0) (2026-08-19)


### Features

* **import:** add overwrite-zone, overwrite and create flags ([1386b9c](https://github.com/mbevc1/tdns/commit/1386b9ce9188184e5ec42031aa05b4427664ff06))
* **import:** add overwrite-zone, overwrite and create flags ([8ab2e08](https://github.com/mbevc1/tdns/commit/8ab2e081b898c369aa6c29f8a143445b1d68208d)), closes [#72](https://github.com/mbevc1/tdns/issues/72)
* **import:** require --file and accept the zone file on stdin ([74ab3c4](https://github.com/mbevc1/tdns/commit/74ab3c4f409f7266f37783835f93e51189b5c4b1))

## [0.7.1](https://github.com/mbevc1/tdns/compare/v0.7.0...v0.7.1) (2026-07-14)


### Miscellaneous Chores

* release 0.7.1 ([afa0aed](https://github.com/mbevc1/tdns/commit/afa0aed6590eec1ce9c1703e8463e33d8635c6fd))

## [0.7.0](https://github.com/mbevc1/tdns/compare/v0.6.2...v0.7.0) (2026-07-06)


### Features

* **list:** support zones list filtering and pagination (API v15.3) ([168c5ea](https://github.com/mbevc1/tdns/commit/168c5ea78b30efd6270cb2a380de81dbc2a81788))


### Miscellaneous Chores

* release 0.7.0 ([477cf47](https://github.com/mbevc1/tdns/commit/477cf47c29013933f516865fb0680febb5a624ca))

## [0.6.2](https://github.com/mbevc1/tdns/compare/v0.6.1...v0.6.2) (2026-06-09)


### Miscellaneous Chores

* release 0.6.2 ([4e5cea8](https://github.com/mbevc1/tdns/commit/4e5cea8e118f4d64935f5265620cd9da538b3c3a))

## [0.6.1](https://github.com/mbevc1/tdns/compare/v0.6.0...v0.6.1) (2026-05-04)


### Features

* align change-password with upstream API ([b8480f0](https://github.com/mbevc1/tdns/commit/b8480f0432a61bd05d03bcc49444c3c431e420ae))


### Bug Fixes

* code formatting ([47b7b3b](https://github.com/mbevc1/tdns/commit/47b7b3b43ab8a5abf4cd1890b52e5f8f3676e406))
* remove unsupported Release Please parameter ([a51cf50](https://github.com/mbevc1/tdns/commit/a51cf5052e34da376e86c6fb38d3b650f79dfc9b))


### Miscellaneous Chores

* release 0.6.1 ([f2d4294](https://github.com/mbevc1/tdns/commit/f2d4294a25c1fe97d85602ce69aee3988aaff2c8))

## [dev] - In Development

### Added
- Zone commands: `list`, `import`, `export`, `delete`
- Record listing: `get-records` with filtering
- Logs: `logs list`, `download`, `delete`, `deleteAll`
- Admin: `list-sessions`, `delete-session`, `create-token`
- Support for config file, env vars, CLI flags
- Optional JSON output for `list`, `import`, `export`, `get-records`
- Colorized console output using `colorama` or `fatih/color`
- Config fallback & default values
- Makefile with helpful targets

### Changed
- Renamed `--type` to `--filter` for consistency
- Added confirmation for destructive actions
- `admin change-password`: align with upstream Technitium API. Now requires
  current password (`-c`/`--current`) plus new password (`-n`/`--new`), with
  optional `-o`/`--totp` and `--iterations` flags. Replaces the previous
  single `-p`/`--pass` flag.

### Fixed
- Removed redundant fallback checks across command files
- Fully repopulated all command logic
