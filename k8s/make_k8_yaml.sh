services=("back-info" "back-rockets" "back-satelites")

n_r_services=("cohetes-consumer" "satelites-consumer" "mtls-server")
declare -i ports=30900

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
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "8080"
        prometheus.io/path: "/metrics"
    spec:
      containers:
        - name: ${service}
          image: ${service}:latest
          imagePullPolicy: Never
          ports:
            - name: metrics
              containerPort: 8080
            - name: grpc
              containerPort: 9000
          env:
            - name: INSTANCE_ID
              valueFrom:
                fieldRef:
                  fieldPath: metadata.name
            - name: KAFKA_BROKER
              value: kafka:9092
          volumeMounts:
            - name: tls-certs
              mountPath: "/etc/ssl/certs/grpc"
              readOnly: true
      volumes:
      - name: tls-certs
        secret:
          secretName: ${service}-secret
---
apiVersion: v1
kind: Service
metadata:
  name: ${service}-metrics
spec:
  clusterIP: None
  selector:
    app: ${service}
  ports:
    - name: metrics
      port: 8080
      targetPort: metrics

---

apiVersion: v1
kind: Service
metadata:
  name: ${service}-grpc
spec:
  type: NodePort
  selector:
    app: ${service}
  ports:
    - name: grpc
      port: 9000
      targetPort: grpc
      nodePort: ${ports}
EOF
ports+=1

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
  replicas: 1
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
            - name: KAFKA_BROKER
              value: kafka:9092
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
