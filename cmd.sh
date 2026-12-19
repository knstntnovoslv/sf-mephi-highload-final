docker build -t highload-exam-app:latest .
docker tag highload-exam-app:latest ghcr.io/ggermashev/highload-exam-app
docker push ghcr.io/ggermashev/highload-exam-app
kubectl delete deployment highload-exam-app -n default
kubectl apply -f app.yaml -n default
kubectl get pods -n default

kubectl --namespace default port-forward svc/highload-exam-app 8080:80
