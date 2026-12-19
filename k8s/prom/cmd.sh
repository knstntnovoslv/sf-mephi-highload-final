helm install prometheus prometheus-community/prometheus -f prom/values.yaml --namespace default
helm upgrade prometheus prometheus-community/prometheus -f prom/values.yaml --namespace default


kubectl port-forward svc/prometheus-server 9090:80 -n default