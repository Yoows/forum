#creer l'image a partir du dockerfile
docker build -t serveur .

#voir la liste des images
docker images

#creer le conteneur
docker run --name mon_conteneur -d -p 8080:8080 serveur

#voir la liste des conteneurs
docker ps -a