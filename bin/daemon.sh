
ACTION=$1
if [ -z "$ACTION" ]; then
  echo "Usage: $0 <start|restart|deploy|stop>"
  exit 1
fi

DOCKERFILE="Dockerfile"

ARCH=$(uname -m)
if [ "$ARCH" = "armv6l" ]; then
  DOCKERFILE="Dockerfile.arm"
fi

LABEL="go-in-go"

copy() {
  sudo cp ${LABEL}.service /etc/systemd/system/
}

build() {
  docker build -t ${LABEL}-server:latest . -f ${DOCKERFILE}
}

restart() {
  sudo systemctl daemon-reload
  sudo systemctl restart ${LABEL}.service
}

if [ "$ACTION" = "start" ]; then
  echo "Starting daemon..."
  copy
  sudo systemctl enable ${LABEL}.service
  build
  sudo systemctl start ${LABEL}.service

elif [ "$ACTION" = "restart" ]; then
  echo "Restarting daemon..."
  copy
  restart

elif [ "$ACTION" = "deploy" ]; then
  echo "Deploying daemon..."
  git checkout dev
  git pull
  build
  copy
  restart

elif [ "$ACTION" = "stop" ]; then
  echo "Stopping daemon..."
  sudo systemctl stop ${LABEL}.service
  sudo systemctl disable ${LABEL}.service
  sudo rm /etc/systemd/system/${LABEL}.service

else
  echo "Invalid action: $ACTION"
  exit 1

fi
