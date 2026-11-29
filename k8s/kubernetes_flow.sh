# Server secret
minikube kubectl -- create secret generic mtls-server-secret \
  --from-file=tls.crt=certs/server.crt \
  --from-file=tls.key=certs/server.key \
  --from-file=ca.crt=certs/ca.crt



services=("back-info" "back-rockets" "back-satelites" "cohetes-consumer" "satelites-consumer")

for service in "${services[@]}"; do 
    minikube kubectl -- create secret generic $service-secret \
        --from-file=tls.crt=certs/$service.crt \
        --from-file=tls.key=certs/$service.key \
        --from-file=ca.crt=certs/ca.crt

done

# Apply resources
minikube kubectl -- apply -f k8s/mtls-server.yaml

for service in "${services[@]}"; do 
    minikube kubectl -- apply -f k8s/$service.yaml
done




# Verify our mTLS connection

minikube kubectl -- logs -l app=back-rockets -f