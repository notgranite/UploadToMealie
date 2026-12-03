# UploadToMealie

small tool that creates new recipes in a [Mealie](https://mealie.io/) instance from URLs

## Usage

* setup: `UploadToMealie --setup  <url> <email> <password>` with `<url>` pointing to the API of the instance
    * creates a file `.uploadtomealiecfg` in the home directory which stores the information
* call `UploadToMealie --url [add] <urlsAsRegex>` to add regexes of new URLs. If only `--url` is passed as parameter, prints all added URLs
* use `UploadToMealie --upload <file>` to upload all URLs in the file that match any of the previously added regexes
