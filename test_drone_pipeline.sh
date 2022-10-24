#!/bin/bash
set -e 

if [ $1 == "" ]; then
  echo "the fist parameter is required"
  exit 1
fi

if touch $1;
  then
    rm $1
  else
    echo "it can not be created the file $1"
    exit 1
fi

echo "hi from a bash file executed since drone" > $1

echo "###### BUILD COMPLETED"