services=("back-info" "back-rockets" "back-satelites")

n_r_services=("cohetes-consumer" "satelites-consumer" "mtls-server")

for service in "${services[@]}"; do 
    cat <<EOF > "k8s/${service}.yaml"
apiVersion: apps/v1
kind: Deployment
metadata:
  name: ${service}
  labels:
    app: ${service}
spec:
  replicas: 3
  selector:
    matchLabels:
      app: ${service}
  template:
    metadata:
      labels:
        app: ${service}
    spec:
      containers:
        - name: ${service}
          image: ${service}:latest
          imagePullPolicy: Never
          env:
            - name: INSTANCE_ID
              valueFrom:
                fieldRef:
                  fieldPath: metadata.name
          volumeMounts:
            - name: tls-certs
              mountPath: "/etc/ssl/certs/grpc"
              readOnly: true
      volumes:
      - name: tls-certs
        secret:
          secretName: ${service}-secret    
EOF

done

for service in "${n_r_services[@]}"; do 
    cat <<EOF > "k8s/${service}.yaml"
apiVersion: apps/v1
kind: Deployment
metadata:
  name: ${service}
  labels:
    app: ${service}
spec:
  replicas: 3
  selector:
    matchLabels:
      app: ${service}
  template:
    metadata:
      labels:
        app: ${service}
    spec:
      containers:
        - name: ${service}
          image: ${service}:latest
          imagePullPolicy: Never
          env:
            - name: INSTANCE_ID
              valueFrom:
                fieldRef:
                  fieldPath: metadata.name
          volumeMounts:
            - name: tls-certs
              mountPath: "/etc/ssl/certs/grpc"
              readOnly: true
      volumes:
      - name: tls-certs
        secret:
          secretName: ${service}-secret    
EOF

done
