mkdir -p certs

# 1. Certificate Authority (CA)
openssl genrsa -out certs/ca.key 4096
openssl req -new -x509 -days 3650 -key certs/ca.key -out certs/ca.crt -subj "/CN=MyK8sCA"

# 2. Server Key & Cert (with K8s Service DNS in SAN)

openssl genrsa -out certs/server.key 2048
openssl req -new -key certs/server.key -out certs/server.csr -subj "/CN=grpc-server-service"
openssl x509 -req -days 365 -in certs/server.csr \
  -CA certs/ca.crt -CAkey certs/ca.key -CAcreateserial -out certs/server.crt \
  -extfile <(printf "subjectAltName=DNS:grpc-server-service,DNS:grpc-server-service.default.svc.cluster.local,IP:127.0.0.1")

# 3. Client Key & Cert
services=("back-info" "back-rockets" "back-satelites" "cohetes-consumer" "satelites-consumer")

for service in "${services[@]}"; do 
    openssl genrsa -out certs/$service.key 2048
    openssl req -new -key certs/$service.key -out certs/$service.csr -subj "/CN=grpc-$service"
    openssl x509 -req -days 365 -in certs/$service.csr \
    -CA certs/ca.crt -CAkey certs/ca.key -CAcreateserial -out certs/$service.crt
    done

rm certs/*.csr certs/*.srl