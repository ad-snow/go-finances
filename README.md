# GO-FINANCES

A simple finance overview webapp with a go backend and vue frontend.

## Setup
1. Clone this repository
   ```bash
   git clone git@github.com:ad-snow/go-finances.git
   cd go-finances
   ```

1. Install go according to the instructions on [their website](https://go.dev/doc/install)
   1. Download the latest version from the site above
   1. Install it (overwriting any old installation). Change the version number if necessary
      ```bash
      cd ~/Downloads
      rm -rf /usr/local/go
      tar -C /usr/local -xzf go1.26.4.linux-amd64.tar.gz
      ```
   1. Add the following line to you `.profile` or `.bash_profile` file
      ```bash
      export PATH=$PATH:/usr/local/go/bin
      ```
1. Install nvm according to the instructions on [their github](https://github.com/nvm-sh/nvm). Change the version number if necessary.
   1. Download and install nvm
      ```bash
      curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.40.5/install.sh | bash
      ```
   1. Source `.bashrc` to activate nvm
      ```bash
      source ~/.bashrc
      ```

1. Install node.js
   ```bash
   nvm install 24
   ```

1. Install node dependencies
   ```bash
   cd go-finances/frontend
   npm install
   ```

## Running
1. Build the frontend
   ```bash
   cd go-finances/frontend
   npm run build
   ```

1. Build the backend and start the server
   ```bash
   cd go-finances
   go run .
   ```

## Development
For development you can tell vite to rebuild the frontend whenever something changes in the source files.
1. Run vite to watch the frontend source folder an rebuild it if necessary
   ```bash
   cd go-finances/frontend
   npx vite build --watch
   ```

1. In a second terminal start the go server
   ```bash
   cd go-finances
   go run .
   ```
