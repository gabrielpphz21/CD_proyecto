change_docker_to_minikube_daemon:
	eval $(minikube docker-env)
build_server:
	minikube image build -t mtls-server:latest -f mtls_server/Dockerfile .
build_microservices:	
	minikube image build -t back-rockets:latest -f back_cohetes/Dockerfile .
	minikube image build -t back-info:latest -f back_info/Dockerfile .
	minikube image build -t back-satelites:latest -f back_satelites/Dockerfile .
	minikube image build -t satelites-consumer:latest -f satelites_consumer/Dockerfile .
	minikube image build -t cohetes-consumer:latest -f cohetes_consumer/Dockerfile .
	minikube image build -t mtls-server:latest -f mtls_server/Dockerfile .

forward:
	bash k8s/forwar.sh

set_up_k8:
	make change_docker_to_minikube_daemon
	make build_microservices
	bash k8s/kubernetes_flow.sh