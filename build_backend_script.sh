#!/bin/bash
set -e 

# example of use
# build_backend_script.sh --env test --dist_directory ./some_path/ --exe_filename server_app.exe


echo "=== backend building start"

SCRIPTPATH="$( cd "$(dirname "$0")" >/dev/null 2>&1 ; pwd -P )"

env=${env:-null}
dist_directory=${dist_directory:-null}
exe_filename=${exe_filename:-null}
target_os=${target_os:-null}
target_arq=${target_arq:-null}

while [ $# -gt 0 ]; do
   if [[ $1 == *"--"* ]]; then
        param="${1/--/}"
        declare $param="$2"
        # echo $1 $2 // Optional to see the parameter:value result
   fi
  shift
done

if [ "$env" == "null" ]; then
  echo "--env: enviroment required"
  exit 1
fi

if [[ "$target_os" == "null" || ( $target_os != "windows" && $target_os != "linux" ) ]]; then
  echo "Error: required --target_os (target operative system) options: [linux, windows]"
  exit 1
fi

if [[ "$target_arq" == "null" || ( $target_arq != "amd64" && $target_arq != "386" ) ]]; then
  echo "Error: required --target_arq (target arquitecture) options: [amd64, 386]"
  exit 1
fi

#repited in build_dist_folder.sh
if ! [[ $env == "test" || $env == "local" ]]; then
  echo "--env: must be test or local, but it was $env"
  exit 1
fi

if [ "$exe_filename" == "null" ]; then
  echo "--exe_filename: name of .exe result"
  exit 1
fi

if [ "$dist_directory" == "null" ]; then
  echo "--dist_directory: distibution directory path required"
  exit 1
fi

if touch $dist_directory/$exe_filename
  then
    rm $dist_directory/$exe_filename
  else
    echo "Error: can not be created the file $dist_directory/$exe_filename"
    exit 1
fi



echo "====== Building exe file..."
echo "env CGO_ENABLED=0 GOOS="$target_os" GOARCH="$target_arq" go build -v -o $dist_directory/$exe_filename ."
env CGO_ENABLED=0 GOOS="$target_os" GOARCH="$target_arq" go build -v -o $dist_directory/$exe_filename .
echo "====== Complented exe Building"



echo "====== Coping required files"
cp -v -r $SCRIPTPATH/templates $dist_directory
cp -v .env $dist_directory
cp -v -r data/ $dist_directory



echo "=== backend building finish"
