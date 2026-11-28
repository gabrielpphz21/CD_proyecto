services=("back-info" "back-rockets" "back-satelites"  "cohete-consumer" "satelite-consumer")

consumers=("cohete-consumer" "satelite-consumer")

for service in "${services[@]}"; do 
    echo "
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
    "

done

for service in "${consumers[@]}"; do 
    echo "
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
        volumeMounts:
        - name: tls-certs
          mountPath: "/etc/ssl/certs/grpc"
          readOnly: true
      volumes:
      - name: tls-certs
        secret:
          secretName: ${service}-secret    
    "

done