trap 'kill 0' EXIT

minikube kubectl -- port-forward svc/prometheus-service 9090:9090 &
minikube kubectl --  port-forward svc/back-info-grpc 9000:9000 &
minikube kubectl --  port-forward svc/back-rockets-grpc 9001:9000 &
minikube kubectl --  port-forward svc/back-satelites-grpc 9002:9000 &

wait