# Server secret
kubectl create secret generic grpc-server-secret \
  --from-file=tls.crt=certs/server.crt \
  --from-file=tls.key=certs/server.key \
  --from-file=ca.crt=certs/ca.crt


# Apply resources

services=("back-info-1" "back-info-2" "back-info-3" "back-rockets-1" "back-rockets-2" "back-rockets-3"
"back-satelites-1" "back-satelites-2" "back-satelites-3" "cohete-consumer" "satelite-consumer")

for service in "${services[@]}"; do 
    kubectl create secret generic $service-secret \
        --from-file=tls.crt=certs/$service.crt \
        --from-file=tls.key=certs/$service.key \
        --from-file=ca.crt=certs/ca.crt

done

for service in "${services[@]}"; do 
    kubectl apply -f k8s/$service.yaml
done




# Verify our mTLS connection

kubectl logs -l app=grpc-client -f