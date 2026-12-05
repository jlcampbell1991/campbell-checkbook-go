#! /bin/bash
source ${HOME}/.bashrc

cd /home/jcampbell/go/campbell-checkbook-go
exec make run ARGS="${@}"