# Tienda

- [Tienda](#tienda)
  - [TODO](#todo)
    - [Bug raro con las fechas nulas y GORM](#bug-raro-con-las-fechas-nulas-y-gorm)
  - [Useful commands](#useful-commands)
  - [SPA: Panel de administracion](#spa-panel-de-administracion)
  - [API](#api)
    - [Api Usuarios = Auth](#api-usuarios--auth)
    - [Api Productos](#api-productos)
      - [Product likes](#product-likes)
      - [Product image](#product-image)
      - [Product comments](#product-comments)
    - [API blogs](#api-blogs)
      - [Blog Images](#blog-images)
      - [Blog Likes](#blog-likes)
      - [Blog Comments](#blog-comments)
    - [API Orders](#api-orders)
    - [API Postal Codes](#api-postal-codes)
    - [Tags](#tags)
  - [SSR (Server side render)](#ssr-server-side-render)
    - [Products](#products)
    - [Blogs](#blogs)
    - [Consultas externas](#consultas-externas)
    - [Crear alpine con curl](#crear-alpine-con-curl)

## TODO

1, Refactorizar para uso de commons mas adecuado
2, Refactorizar para uso de constantes cumunes

### Bug raro con las fechas nulas y GORM

Cuando una fecha tiene valor y la siguiente es nula GORM al parecer
sobre escribe la fecha nula con la ultima fecha con valor, se nota porque
regresa registro de fechas con exactamente la misma fecha y con milisegundos
lo cual es casi imposible que eso ocurra

en src/product/product_repository.go
  esta cleanRepitedOnHomeScreen(...

**Solucion**: No usar fechas nulas en bd, en cambio usar el default como
fecha uno, por ejemplo, abajo podemos ver la forma de declarar una
columna con fecha uno, la cual se interpretara como vacio.

```r
add_column("table", "col", "timestamp", {"default": "0001-01-01 00:00:00"})
```

## Useful commands

1, Compile on windows for linux

```r
env GOOS="linux" GOARCH="amd64" go build -o server_app_z1.exe .
```

2, Upload file to server

```r
scp -r -P22 ./server_app_xx.exe admin@139.144.231.244:/home/admin
```

## SPA: Panel de administracion

Peticion con el navegador

```r
#Use in the browser
http://www.artesaniastlaxco_local.com:8000/api/admin
```

## API

### Api Usuarios = Auth

1, get all users

```r
curl http://www.artesaniastlaxco_local.com:8000/api/users \
    --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NDUyMTQ0ODMsImp0aSI6Ijc5In0.jfiR0soCJat9zn1d1grNERc3_BW39vtz41b9qDoxyq4" \
    | json_pp
```

2, Add user

```r
curl http://www.artesaniastlaxco_local.com:8000/api/users \
    --header "Content-Type: application/json" \
    --request "POST" \
    --data '{ "email": "mario1@email.com", "password": "mario1" }'
```

3, Get user by id

```r
curl http://www.artesaniastlaxco_local.com:8000/api/users/80 \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NDMyMjQ0ODIsImp0aSI6Ijc5In0.1tLAnb-bsj7uJ0YREcNZoMf6MxXezvC5JGfggn9HxzI" \
  | json_pp
```

4, Update user

```r
curl http://www.artesaniastlaxco_local.com:8000/api/users \
    --include \
    --request "PUT" \
    --header "Content-Type: application/json" \
    --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NDMxNTk0MTUsImp0aSI6Ijc5In0.ro68MWf-Nki08rPhhIxAT6CRdhuXmA-pov4pvWkDApY" \
    --data '{ "id": 2, "email": "Train6" }'
```

5, Delete user

```r
curl http://www.artesaniastlaxco_local.com:8000/api/users/80 --request "DELETE" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NDMyMjQ0ODIsImp0aSI6Ijc5In0.1tLAnb-bsj7uJ0YREcNZoMf6MxXezvC5JGfggn9HxzI"
```

6, Activate user

```r
curl http://www.artesaniastlaxco_local.com:8000/api/users/1/activate/XXX
```

7, Login

```r
curl http://www.artesaniastlaxco_local.com:8000/api/users/login \
  --include \
  --header "Content-Type: application/json" \
  --request "POST" \
  --data '{ "email": "mario3@email.com", "password": "mario3" }'

```

8, Find all allowed makers

```r
curl http://www.artesaniastlaxco_local.com:8000/api/users/allowed-makers --request "GET"
```

9, See user image found by id_image

```r
browser: http://www.artesaniastlaxco_local.com:8000/api/users/images/1
```

### Api Productos

1, get All products

```r
curl http://www.artesaniastlaxco_local.com:8000/api/products \
  --request "GET" | json_pp
```

2, add a new product, add product, save product

- id product will be ignored

```r
curl http://www.artesaniastlaxco_local.com:8000/api/products \
  --request "POST" \
  --include \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NTcxNzU4NjAsImp0aSI6Ijc5In0.F-PyYWdcBkbY-xIprWwFpH57tBjl2xRTuSgmI-F4S8s" \
  --data '{ "name":"Producto 1", "price":1001, "description":"Some product description 1" }'
```

- add product with tags

```r
curl http://www.artesaniastlaxco_local.com:8000/api/products \
  --request "POST" \
  --include \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2ODEwMTQwOTEsImp0aSI6Ijc5In0.JWUzQ46ByiU1UTlG970dJXHJ2faQ5i8envD66ttHA-A" \
  --data '{ "name":"Producto 1", "price":1001, "description":"Some product description 1", "tags": [{"name":"madera"}, {"name":"juguete"}]}'
```

3, update a product

- In the payload the id product is required

```r
curl http://www.artesaniastlaxco_local.com:8000/api/products \
  --request "PUT" \
  --include \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NzIwNDc4NTIsImp0aSI6IjEwMSJ9.BhgDcDbrun5fv1yEdSIndIJNj2M5vegst_gCirH6Zm4" \
  --data '{ "id": 3, "name":"Producto 33", "price":200, "image":"Some.33", "description":"Some product description 3" }'
```

4, delete a product by id

```r
curl http://www.artesaniastlaxco_local.com:8000/api/products/3 \
  --request "DELETE" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NzIwNDc4NTIsImp0aSI6IjEwMSJ9.BhgDcDbrun5fv1yEdSIndIJNj2M5vegst_gCirH6Zm4" \
  --include
```

6, Get products by manufacturer

- jwt required

```r
curl http://www.artesaniastlaxco_local.com:8000/api/products-admin \
  --request "GET" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NzE4NDczNTIsImp0aSI6IjEwMSJ9.XFx8xOzy48yneV9sgpyY2VmIKTLEPsJrFHezb2uaQTs" \
  | json_pp

```

#### Product likes

5, add like to product

- The tokes is optional, where if this is emply the anonymous user will be used

```r
curl http://www.artesaniastlaxco_local.com:8000/api/products/4/like \
  --request "POST" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NDUyNDM0NjEsImp0aSI6IjgyIn0.zTMVlrAwRMpaKtXqUu1-foFwqXaWdvYNlU8C05VLCHY"
```

6, remove like to product

- The tokes is optional, where if this is emply the anonymous user will be used

```r
curl http://www.artesaniastlaxco_local.com:8000/api/products/1/like \
  --request "DELETE" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NDUyNDM0NjEsImp0aSI6IjgyIn0.zTMVlrAwRMpaKtXqUu1-foFwqXaWdvYNlU8C05VLCHY"
```

#### Product image

7, See image product by Id Image

- Use the browser and this will show the image

```r
http://192.168.1.81/api/products/image/1

```

8, add image to product

```r
curl 'http://192.168.1.81/api/products/2/images' \
  -H 'Content-Type: multipart/form-data; boundary=----WebKitFormBoundaryjNS3Ls6gNAOJjc2g' \
  --data-raw $'------WebKitFormBoundaryjNS3Ls6gNAOJjc2g\r\nContent-Disposition: form-data; name="file"; filename="small_green.png"\r\nContent-Type: image/png\r\n\r\n\r\n------WebKitFormBoundaryjNS3Ls6gNAOJjc2g--\r\n'
```

8, add image to product

```r
curl 'http://192.168.1.81/api/products/image/3' \
  --request "DELETE" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NTczNDc5MjcsImp0aSI6Ijc5In0.hJDKQw1JTP4XD_vRix4u5hbM89lTbgSpSdP_1FqlhU8"
```

#### Product comments

- The id user is get from the token

1, Add comment to product

```r
curl http://www.artesaniastlaxco_local.com:8000/api/products/1/comment \
  --request "POST" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NTg5ODYwNTcsImp0aSI6Ijc5In0.QK0ltvGbTp5V3PoZj-gUiFjHGOPiGYu8n1YU83J1fNQ" \
  --data '{ "IdProduct": 1, "content": "First comment", "rating": 3 }'
```

1,1 Add response to a product

- required response_to

```r
curl http://www.artesaniastlaxco_local.com:8000/api/products/13/comment/14 \
  --request "POST" \
  --data '{ "content": "First response to product 13 to comment 14" }' \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NjQwNjA2NjUsImp0aSI6Ijc5In0.QdLuY-6vWwMYUeeHYkNiFRrHS9RxkDKyiW1i79aorf8"
```

2, Delete comment

```r
curl http://www.artesaniastlaxco_local.com:8000/api/products/1/comment/9 \
  --request "DELETE" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NTg5ODYwNTcsImp0aSI6Ijc5In0.QK0ltvGbTp5V3PoZj-gUiFjHGOPiGYu8n1YU83J1fNQ"
```

3, Get all comments

```r
curl http://www.artesaniastlaxco_local.com:8000/api/products/comments \
  --request "GET" \
  --header "Token:  eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NjQwODUzMjQsImp0aSI6Ijc5In0.zLsCmrWSWYxOUFVY1Z5k4ssY27h17jXNMWl4pltlW2Y"
  
```

### API blogs

1, get all blogs

```r
curl http://www.artesaniastlaxco_local.com:8000/api/blogs --request "GET" | json_pp
```

2, find by id

```r
curl http://www.artesaniastlaxco_local.com:8000/api/blogs/2 --request "GET" | json_pp
```

4, add blog

- id blog will be ignored

```r
curl http://www.artesaniastlaxco_local.com:8000/api/blogs --request "POST" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NjE4Mjk3MjEsImp0aSI6Ijc5In0.hKTme8DOE65PAoGYKQvb1qLUboNhQaAj4rMkLQPLLyk" \
  --data '{ "title": "Algo 2", "body": "<XX>...</XX><p>...", "abstract": "Some abstract ...", "thumbnail": "data:image/png;base64,xx...==", "author": null, "createdAt": null, "updateAt": null }' \
  | json_pp
```

- Create a blog with onHomeScreen

```r
curl http://www.artesaniastlaxco_local.com:8000/api/blogs --request "POST" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NjE4Mjk3MjEsImp0aSI6Ijc5In0.hKTme8DOE65PAoGYKQvb1qLUboNhQaAj4rMkLQPLLyk" \
  --data '{ "onHomeScreen": "2022-01-01T01:11:01Z", "title": "Algo 3", "body": "<XX>...</XX><p>...", "abstract": "Some abstract ...", "thumbnail": "data:image/png;base64,xx...==", "author": null, "createdAt": null, "updateAt": null }' \
  | json_pp
```

5, update blog

- The id is required in the json body

```r
curl http://www.artesaniastlaxco_local.com:8000/api/blogs --request "PUT" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NjE4Mjk3MjEsImp0aSI6Ijc5In0.hKTme8DOE65PAoGYKQvb1qLUboNhQaAj4rMkLQPLLyk" \
  --data '{ "id": 5, "title": "Algo 333", "body": "<XX>333</XX><p>...", "abstract": "Some abstract 333", "thumbnail": "data:image/png;base64,xx...333" }' \
  | json_pp
```

- Update just a field, it's required the ID and the field to update

```r
curl http://www.artesaniastlaxco_local.com:8000/api/blogs --request "PUT" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NjE4Mjk3MjEsImp0aSI6Ijc5In0.hKTme8DOE65PAoGYKQvb1qLUboNhQaAj4rMkLQPLLyk" \
  --data '{ "id": 5, "onHomeScreen": "2022-01-01T01:13:33Z" }' \
  | json_pp
```

4, delete a blog by id

```r
curl http://www.artesaniastlaxco_local.com:8000/api/blogs/3 \
  --request "DELETE" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NTExMTY4MTYsImp0aSI6Ijc5In0.7mai9dtJhPEpEMyYBDcEDf_IJ2w0PcPj-JPbEhEPdZs" \
  | json_pp
```

#### Blog Images

Note: The image is addded and updated via base64 in the correspondenting requests for that

3, show image

```r
#Use in the browser
http://www.artesaniastlaxco_local.com:8000/api/blogs/1/image
```

#### Blog Likes

5, add like to blog

- The tokes is optional, where if this is emply the anonymous user will be used

```r
curl http://www.artesaniastlaxco_local.com:8000/api/blogs/2/like \
  --request "POST" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NDUyNDM0NjEsImp0aSI6IjgyIn0.zTMVlrAwRMpaKtXqUu1-foFwqXaWdvYNlU8C05VLCHY"
```

6, remove like to blog

- The tokes is optional, where if this is emply the anonymous user will be used

```r
curl http://www.artesaniastlaxco_local.com:8000/api/blogs/2/like \
  --request "DELETE" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NDUyNDM0NjEsImp0aSI6IjgyIn0.zTMVlrAwRMpaKtXqUu1-foFwqXaWdvYNlU8C05VLCHY"
```

#### Blog Comments

Only logged user can comment.

1, Add comment

- The id user is get from the token

```r
curl http://www.artesaniastlaxco_local.com:8000/api/blogs/1/comment \
  --request "POST" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NjQ2NjM0OTgsImp0aSI6Ijc5In0.HP_e5OEEkWB4qJMxi2GUqboyoi912JXS_kdDzvYQwzo" \
  --data '{ "IdBlog": 1, "text": "First comment", "rating": 3 }'
```

2, Delete comment

```r
curl http://www.artesaniastlaxco_local.com:8000/api/blogs/1/comment/9 \
  --request "DELETE" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NTg5ODYwNTcsImp0aSI6Ijc5In0.QK0ltvGbTp5V3PoZj-gUiFjHGOPiGYu8n1YU83J1fNQ"
```

3, Add response to comment of blog

- required response_to

```r
curl http://www.artesaniastlaxco_local.com:8000/api/blogs/13/comment/14 \
  --request "POST" \
  --data '{ "content": "First response to product 13 to comment 14" }' \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NjQwNjA2NjUsImp0aSI6Ijc5In0.QdLuY-6vWwMYUeeHYkNiFRrHS9RxkDKyiW1i79aorf8"
```

### API Orders

1, Add Order

```r
curl http://www.artesaniastlaxco_local.com:8000/api/orders \
  --include \
  --request "POST" \
  --data '{ "id_user": 1, "products": [ { "id_product": 1, "amount": 3 }, { "id_product": 91, "amount": 1 } ] }'
```

2, Find by ids

```r
curl http://www.artesaniastlaxco_local.com:8000/api/orders/find \
  --include \
  --request "POST" \
  --data '[1,2,3]'
```

3, Delete by id


```r
curl http://www.artesaniastlaxco_local.com:8000/api/orders/1 --request "DELETE" | json_pp
```

4, Confirm order by client

Used by the client to say he already make a payment

- The order must belong to the client, but if the order belongs to anonymous
  user so the order its going to be owned by the logged user.

```r
curl http://www.artesaniastlaxco_local.com:8000/api/orders/1/confirmByClient \
  --request "PUT" \
  --header "Token: eyJhbGciOfJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NTUxOTA3MzQsImp0aSI6IjIifQ.tinqy68DlRk2IMpOTwdsgUVOosx-FFL3gQYX3oKg2AE"
  | json_pp
```

6, Confirm by staff

Used by the admin to say that the staff check the payment and its ok.

- admin user required

```r
curl http://www.artesaniastlaxco_local.com:8000/api/orders/1/confirmByStaff \
  --request "PUT" \
  --header "Token: eyJfbGciOiJIUzd1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NTUxOTA3MzQsImp0aSI6IjIifQ.tinqy68DhRk2IMpOTwdsgUVOos6-FFL3gQYX3oKg2AE" \
  | json_pp
```

5, Find All

- admin user required

```r
curl http://www.artesaniastlaxco_local.com:8000/api/orders \
  --request "GET" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NTUzNTkyNzksImp0aSI6Ijc5In0.LjaV5IU3ZcVETZkRssuEpz3gL-FQTUE4GqboJkVvBEM" \
  | json_pp
```

6, Get orders of user logged

- token required

```r
curl http://www.artesaniastlaxco_local.com:8000/api/orders/findByUserLogged \
  --request "GET" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2Nzc2NjE4MjMsImp0aSI6IjEwMiJ9.qaL7s10gZGLAsbCPVVTjLt1DjHUXI88Fpf-NQ2OL_Rw" \
  | json_pp
```

6, Get orders of user logged resumed

- token required

```r
curl http://www.artesaniastlaxco_local.com:8000/api/orders/findByUserLoggedResume \
  --request "GET" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NzY1MjM4NjEsImp0aSI6IjEwMiJ9.696BBOuzPX7ohUt1GTcR_ULS2YLTdim9cIQb_v8zbGM" \
  | json_pp
```

7, get info payment

```r
curl http://www.artesaniastlaxco_local.com:8000/api/orders/paymentInfo \
  --request "GET" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NjUwMDQ1OTgsImp0aSI6Ijc5In0.V9xqyLx1tuDkmmVsNuRMj8FfwcVcTmJnKGX9PePMe_4" \
  | json_pp
```

8, get sold out products of an order

- It will check if any of the products of the order indicated by its id
  in the path, there is some sold out product.
- for example, if return [2,5] it means that the products with these ids
  can NOT be delivered because the amount requested is bigger that the
  availability.
- for example. if return `null` (no quotes) it means that all the products
  can be delivered because the amount requested is less that the availability.

```r
curl http://www.artesaniastlaxco_local.com:8000/api/orders/53/checkSoldOutProductIds --request "GET"
```

9, get ship cost aproximation

```r
curl http://www.artesaniastlaxco_local.com:8000/api/orders/calcShipCost \
  --request "GET" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2Nzc1NTg3NTgsImp0aSI6IjEwMiJ9.Zb5WdQryUVZ2mxdttnahpLgKFCN2sQEV9xhJj_MF3Rw" \
  | json_pp
```

10, Save notes of order.

- Token required, based on the role in the token, if is admin can save
  any note* property, but if not is admin and the token.idUser and order.idUser
  are the same (the order belong to him) can save only noteClient, otherwise
  will return a 403 error.

```r
curl 'http://www.artesaniastlaxco_local.com:8000/api/orders/16/note' \
  -X PUT \
  -H 'token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2NzgzOTc1NDgsImp0aSI6Ijc5In0.EX19PCyMHk8J5k4sqQ5VggaFZ2tg_ksYRQcWsUxCl0k' \
  --data-raw '{"id":16,"noteStaffToClient":"XXXX","noteStaffPrivate":"XXXX","noteClient":"XXXX"}'
```

11, Set sentAt to mark the moment when it was sent the package of the order.

- Token with admin role is required

```r
curl http://www.artesaniastlaxco_local.com:8000/api/orders/1/confirmSentAt \
  --request "PUT" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2Nzc1NTg3NTgsImp0aSI6IjEwMiJ9.Zb5WdQryUVZ2mxdttnahpLgKFCN2sQEV9xhJj_MF3Rw" \
  | json_pp
```

12, Set sentAt to mark the moment when it was sent the package of the order.

- Client's token required and the order.idUser must match with toket.iduser,
  in other words the client that do the request must be the owner of the order
  that is will be confirmed

```r
curl http://www.artesaniastlaxco_local.com:8000/api/orders/1/confirmDeliverByClient \
  --request "PUT" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2Nzc1NTg3NTgsImp0aSI6IjEwMiJ9.Zb5WdQryUVZ2mxdttnahpLgKFCN2sQEV9xhJj_MF3Rw" \
  | json_pp
```

12, Set now to column orders.confirm_delivered_at_by_staff to indicate the
staff check the link of the delivery and this it was already delivered

- Token with admin role required

```r
curl http://www.artesaniastlaxco_local.com:8000/api/orders/1/confirmDeliveredAtByStaff \
  --request "PUT" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2Nzc1NTg3NTgsImp0aSI6IjEwMiJ9.Zb5WdQryUVZ2mxdttnahpLgKFCN2sQEV9xhJj_MF3Rw" \
  | json_pp
```

### API Postal Codes

CAUTION: This endpoint needs the file /artt/dep/postal_codes_db.txt, that
is from [correosdemexico.gob.mx](https://www.correosdemexico.gob.mx/SSLServicios/ConsultaCP/CodigoPostal_Exportar.aspx)
and then transformaed to a linux format with `iconv --from-code=ISO-8859-15 original.txt -o good.txt`

1, get State and municipe from pastal code

```r
curl http://www.artesaniastlaxco_local.com:8000/postalCode/90250 --request "GET" \
  | json_pp
```

### Tags

1, find all tags

```r
curl http://www.artesaniastlaxco_local.com:8000/api/tags --request "GET"
```

2, save tag

- Required admin or products role

```r
curl http://www.artesaniastlaxco_local.com:8000/api/tags \
  --request "POST" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2ODE0NjAzMDcsImp0aSI6Ijc5In0.KRwzqREjeTs0HyslBqYvPVuwzCFZM6auOJnBRAgNYJA" \
  --data '{"id":1,"name":"madera"}'
```

2, delete tag

- Required admin or products role

```r
curl http://www.artesaniastlaxco_local.com:8000/api/tags/1 \
  --request "DELETE" \
  --header "Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2ODE0NjAzMDcsImp0aSI6Ijc5In0.KRwzqREjeTs0HyslBqYvPVuwzCFZM6auOJnBRAgNYJA"
```

## SSR (Server side render)

### Products

```r
#Use in the browser
http://www.artesaniastlaxco_local.com:8000/products
```

```r
#Use in the browser
#El id del producto debe estar al final y le debe de prececeder un guion medio (-)
http://192.168.1.81/products/nombre-producto-11
```

### Blogs

```r
#Use in the browser
http://www.artesaniastlaxco_local.com:8000/blogs
```

```r
#Use in the browser
#The Blog's ID must be at the end of the url, and must be precedided by a middle dash (-)
http://192.168.1.81/blogs/el-titulo-del-blog-1
```

### Consultas externas

Consultar a ups cotizacion de envio, y con grep filtrar solo el total

```bash
curl 'https://wwwapps.ups.com/ctc/results' \
  -X POST \
  -H 'User-Agent: Mozilla/5.0 (X11; Ubuntu; Linux x86_64; rv:109.0) Gecko/20100101 Firefox/110.0' \
  -H 'Accept: text/html, */*; q=0.01' \
  -H 'Accept-Language: en-US,en;q=0.5' \
  -H 'Accept-Encoding: gzip, deflate, br' \
  -H 'Content-Type: application/x-www-form-urlencoded; charset=UTF-8' \
  -H 'Referer: https://wwwapps.ups.com/ctc/request?loc=es_MX&appId=fctc' \
  -H 'X-Requested-With: XMLHttpRequest' \
  -H 'Origin: https://wwwapps.ups.com' \
  -H 'Sec-Fetch-Dest: empty' \
  -H 'Sec-Fetch-Mode: cors' \
  -H 'Sec-Fetch-Site: same-origin' \
  -H 'Connection: keep-alive' \
  -H 'Cookie: sharedsession=39df5ea3-dfdc-4768-aee6-2751fa21dfb1:m; ups_language_preference=es_MX; AKA_A2=A; _abck=DB0FD09BB9F279C6D22F920F016ACF7A~0~YAAQBCwtFyyIIIuGAQAAbgCrkwnDWtik4MFcy6P4NRdfyGuPBN9Y+eoQmc6gmvXnmQg+gkuI7h2p/c1NkwjH2tL7axaoQ2fgAeD3RiSR8nA1DMlo+njFDWDKCwDnzulew90j+Wk5UAZscA6fNksFzaBpoPKhhc4gzycYnPo9zviEvyGrKx7geQb0sQHEFzHXfGSKR8wER8CZMcge/y7c6slj6d0jFmYNyEtMPLZmKnOae/peARIKOCGao05xlnPC5uYNGL+uUCYqQ5npp3w2fDmtn4SSyQyG9pr/WYaDF+B7kj7LJXFF2sFbwvVIOUnbVgMlMyHkpPgsDqTkSJRCPpc7Iwi8J5/RUOw873lpGz+jgthzHrfJRfHhFueuSl1I+nRq7yBMVi7r9Y4YDXoKPInvEjO6~-1~-1~1677518242; ak_bmsc=EB1C390AAA7B6C96A5781435190AADE5~000000000000000000000000000000~YAAQESwtFxw6cZOGAQAAIQKokxINNpSGtoIohK07RvwAqLKvV4vxsteW6QnzmcJAB/SyWGEpBu1o5ZY09W0Ng1qUctycr0s32qpiIL3dqQLjhk/SCHDrqphl1nhoL8GrO6FXCGOu7ny4/5nCuQqdxiKszoWIJ1ZcEadPAfFS1DPyXfDoeKW0+p4Jcum4vrt3oGLpREg60tsZe964Rzd72X6iqgDlml7A7fZotP7LAPSDxDHvpNyNABZDqGTMk44cycsQVC+ieplN8BKmDJo4InKobnn9bdUeJdy+rzB+p2Wo7CXlUAEgCr9Zp5KzCcrmEdIvlh7e5p9bSKBz6QSgMPigXlq60qxmGOfVDcN8Iww8UUcrO1rUCr+fYoXZxxozzAniD4dPTnvL; bm_sz=638A5AF3D19B155DAE010B1D53D8D847~YAAQESwtFx46cZOGAQAAIQKokxJrWzsDEvo+vsIK+ecj8qo96RiMvSjmQs4cEcJkd7swMdcIBSD4nkmeU13IlHSCLnJBOAjgE8wq8W2icuzm3cuLe3Rl+Je46Mm1MofgnuY430ZgW1qCALjOxrPg5BNPjUwCFcbxn9wws3vIb+07i8AHEkDIrviTMqGJTwkv7jjAdUxVcPIwRhDZnlePvkmr98pfdg7pMW4fEerhrG8bwbCULb6Gy2bXajgsjeqierESbtkkx0oYKoiaoVG2X6TI1v0bR+Y1exxA3Guypf8=~3687474~3163459; PIM-SESSION-ID=PdneJALra0OEMv8g; utag_main=v_id:018693a80ab8001b50a6404ec96c0504e00320110086e$_sn:1$_se:25$_ss:0$_st:1677517761224$ses_id:1677514508984%3Bexp-session$_pn:5%3Bexp-session$fs_sample_user:false%3Bexp-session$dc_visit:1$dc_event:25%3Bexp-session$vapi_domain:ups.com$_prevpage:wwwapps%3Amx%3Aes%3Actc%3Arequest%3Bexp-1677519561185$_prevpageid:shipping%2Fwwdt%2Ftim(1ent).html%3Bexp-1677519561186; CONSENTMGR=consent:true%7Cts:1677514509000; s_fid=78AE5E3859993E8A-2226EA35861B6FF0; s_nr=1677515961242-New; s_vnum=1677650400797%26vn%3D1; s_invisit=true; dayssincevisit=1677515961242; dayssincevisit_s=First%20Visit; s_cc=true; HASSEENNOTICE=TRUE; CTCSessionDataV5=5b034f3cc637492e9067a9f85276778e:T27sXeD4yqLFLxETp5wS6Rl0HYjpr6kQxqyMR6rGbgw=' \
  -H 'Pragma: no-cache' \
  -H 'Cache-Control: no-cache' \
  -H 'TE: trailers' \
  --data-raw 'timeOnlyRts=false&ctcModPkgType=null&ivrPkgType=null&ctcModAccountFlag=show&ctcModLoginStatus=null&ctcModuleWeight=null&ctcModuleWeightType=null&importFlag=&assume=&rtsFlag=&destCtyCurrency=&destCtyDimUnit=&destCtyUom=&destCtyUomKey=&afcity=null&afpostal=null&afcountry=null&prefCity=null&prefPostal=null&prefcountry=null&addressCountry=null&userId=&A_Resi=null&isResidential=null&addressDiffFromBook=NO&addressBookCompanyOrName=&addresseName=&addressLine1=&addressLine2=&addressLine3=&addressCity=null&addressZip=null&resComDet=null&addressBookState=null&requestor=&requestor=&taxIndicator=null&DeSurInd=null&AccNum=null&returnURL=null&page=shipping%2Fwwdt%2Ftim(1ent).html&loc=es_MX&lanCancelURL=&packageLetter=null&selectedAccountNumber=&selectedAccountClassification=null&isSelectedAccountABREnabled=&isSelectedAccountGBPalletEnabled=null&accImsFlag=false&accType=null&accSelectedCountry=null&jsDisabled=null&isAccountSelected=null&modDestResidetail=null&destRes=null&modWeightUnit=null&modDimUnit=null&modContainer=null&modWeight=null&modLength=null&modWidth=null&modHeight=null&modDeclValue=null&modDropOfChoice=null&modPickUpMethod=null&modDailyPickUp=null&modValueAdded=null&modPickUpMethod1=null&modPickupAdded=null&modRequestor=null&modCustomValue=null&modSameValue=null&isModifyClicked=null&modOrigCity=null&modOrigZip=null&modOrigCountry=null&modDestCity=null&modDestZip=null&modDestCountry=null&selectpackaging=null&mypacking=Mis+Empaques&upsletter=UPS+Envelope&expressbox=UPS+Express+Box&smallbox=UPS+Express+Box+-+Small&mediumbox=UPS+Express+Box+-+Medium&largebox=UPS+Express+Box+-+Large&tube=UPS+Tube&pack=UPS+Pak&tenkg=UPS+Worldwide+Express+10KG+Box&twentyfivekg=UPS+Worldwide+Express+25KG+Box&palletPkgType=Pallet&timeOnlyCountries=AS%2CAD%2CAI%2CAG%2CAM%2CAW%2CBB%2CBY%2CBZ%2CBJ%2CBT%2CBW%2CVG%2CBN%2CBF%2CKH%2CCV%2CCF%2CTD%2CCG%2CCK%2CDM%2CGQ%2CER%2CFO%2CFJ%2CGF%2CPF%2CGA%2CGM%2CGE%2CGL%2CGD%2CGP%2CGU%2CGN%2CGW%2CGY%2CHT%2CIS%2CJM%2CKI%2CLA%2CLB%2CLS%2CLR%2CLI%2CMK%2CMG%2CMV%2CML%2CMH%2CMQ%2CMR%2CFM%2CMC%2CMN%2CMS%2CMP%2CME%2CNA%2CNP%2CAN%2CNC%2CNE%2CNF%2CPW%2CPG%2CRE%2CSM%2CSN%2CSC%2CSL%2CSB%2CKN%2CLC%2CVC%2CSR%2CSZ%2CSY%2CTJ%2CTG%2CTO%2CTT%2CTC%2CTV%2CUZ%2CVU%2CWF%2CWS%2CYE&simpleRateXS=Extrapeque%26ntilde%3B&simpleRateS=Peque%26ntilde%3Bo&simpleRateM=Mediano&simpleRateL=Grande&simpleRateXL=Extra+grande&isOrigDestDutiable=false&nrfErrorFreightForward=&promoDiscountEligible=&billableWeightIndicator=&customerClassificationCode=&abrEligible=&useAcc=null&modAccNumIn=null&ctcModuleLogin=null&quoteTypeQcc=estimateTimeCost.x&origtype=&datevalue=&noofpackages=1&quoteselected=estimateTimeCost.x&nextclicked=next&fromaddORcountry=&itsQuickquote=no&onChangeAccValue=&quickQuoteTypePackageLetter=&transitTimeSelected=&shipmentTypeFreight=smallORPallet&origCurrency=MXN&usPR=&dismissLink=&metricUnit=CM&containerSelected=21&fromCountryChange=false&toCountryChange=false&ratingQuoteTypeTime=null&ratingQuoteTypeDetail=null&ratingQuoteTypePackage=null&ratingQuoteTypeLetter=null&ratingHowWillRetail=null&ratingHowWillDriver=null&ratingHowWillDotCom=null&ratingHowWillOneEight=null&ratingDailyPick=null&ratingPackType=null&ratingDestTypeRes=null&ratingOrigTypeRes=&ratingDestTypeComm=null&preferenceaddresskey=000&palletselected=0&refreshmod1=&shipDate=2023-03-03&accountPrefpickup=null&accountPrefgiveDriver=null&palletEligable=null&imsStatus=null&ipaParameter=&DAF=&HFP=&ddoPref=false&pickupSupportIndicator=true&countriesToCheckDropOffLocations=true&countriesSupportingPickupsDomestic=US%2CPR&shipmenttype=smallPkg&quoteType=estimateTimeCost.x&pageRenderName=summaryResults&quoteType=quickTimeCost&quoteType=quickTimeCost&quoteType=estimateTimeCost.x&quoteType=transitTimeOnly&origCountry=MX&origPostalCode=90300&origCity=APIZACO&origStates=&casuiCountrySearch=MX&casuiStreetSearch=&casuiPostalCodeSearch=&casuiCitySearch=&casuiStateSearch=emptyState&casuiPrefix=orig&casuiId=City&shipmentType=smallPkg&destCountry=MX&destPostalCode=09750&destCity=Iztapalapa&destStates=&uapDetails_locationId=&uapDetails_CompanyName=&uapDetails_AddressLine1=&uapDetails_AddressLine2=&uapDetails_City=&uapDetails_State=&uapDetails_Zip=&uapDetails_Phone=&uapDetails_Country=&destResident=01&pickerDate=03%2F03%2F2023&currencyScalar=&currencyUnits=MXN&weight=1&weightType=KGS&packagesMod1=1&pickupPrefSel=0&deliveryPrefSel=0&destPostal=09750&destCity=IZTAPALAPA&origPostal=90300&origCity=APIZACO&recalculateAccessorials=&simpleRateSel=&panel2dropdownSR=&panel2dropdown=21&btnSimpleRate=on&shipDimUnitSR=IN&packageLength=&packageWidth=&packageHeight=&container=21&length1=46&width1=32&height1=10&diUnit=CM&weight1=2&shipWeightUnit=KGS&packages=1&sameValues=YES&currency1=2000&declaredValCurrencyUnit=MXN&page=accessorialModule&origCurrency=&modValueAdded=null&currency=null&destinationCountryRequiresCODAmount=true&defaultCODCurrencyForDestination=MXN&inches=pulgadas&codAmount=&DCALL=DCALL&signRequiredALL=DSS&return_label=ERL&return_label_coc=ERL&pickupMethod1=1&WWEFMT=&WWEFIT=&ctc_second_submit=10' \
  | gunzip \
  | grep -oP '<strong id="grandTotalRow0">\K[^<\/strong>]+' > resp_data.html

# ===== Acortado
```

Consultar a Estafea

```bash
curl 'https://cotizadorsitecorecms.azurewebsites.net/Cotizador/' \
  -X POST \
  -H 'User-Agent: Mozilla/5.0 (X11; Ubuntu; Linux x86_64; rv:109.0) Gecko/20100101 Firefox/110.0' \
  -H 'Accept: text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8' \
  -H 'Accept-Language: en-US,en;q=0.5' \
  -H 'Accept-Encoding: gzip, deflate, br' -H 'Content-Type: application/x-www-form-urlencoded' \
  -H 'Origin: https://cotizadorsitecorecms.azurewebsites.net' \
  -H 'Connection: keep-alive' \
  -H 'Referer: https://cotizadorsitecorecms.azurewebsites.net/?lang=0' \
  -H 'Cookie: __RequestVerificationToken=NWNHMOMYRpplVMIb2BdZmAx_8_MjarSefNSSVThwrbXhfA_5gVuDQeX-zcu1p_M_lzk6TknNdpp6YRHb9c1ZjCTqk9KesEsYlGQsdFG1y9Q1; ARRAffinity=4a438dcdd7b5e55c39bf9aad1359c76c48fd83437f5256e4cee02ef734544404; ARRAffinitySameSite=4a438dcdd7b5e55c39bf9aad1359c76c48fd83437f5256e4cee02ef734544404' \
  -H 'Upgrade-Insecure-Requests: 1' \
  -H 'Sec-Fetch-Dest: iframe' \
  -H 'Sec-Fetch-Mode: navigate' \
  -H 'Sec-Fetch-Site: same-origin' \
  -H 'Sec-Fetch-User: ?1' \
  -H 'Pragma: no-cache' \
  -H 'Cache-Control: no-cache' \
  --data-raw '__RequestVerificationToken=76swXw5gVSOzFQdRW8Hcj-HVslVn_gIX4IXCk76bpQkZxarlbzecF-oHrjOIDi7caxybgAAYJXYcgjnTc4-9VS8xcArQAqcecVzvLXGkQUI1&zipCodeOri=90300&zipCodeDes=20400&typeRateQuote=1&weightPackage=2&highPackage=12&longPackage=32&widthPackage=19' \
  | gunzip \
  | grep -oP '<div id="cost_total_0">\K[^<\/div>]+' > stafeta_total.html

#Nota: existen los precios cost_total_0, cost_total_1 y cost_total_2, pero
#es el 0 el que al parecer, es el unico que siempre esta, ya que el 1 y 2
#en determinadas ocaciones no lo regresa.
```

### Crear alpine con curl

```dockerfile
FROM alpine:3.16
RUN apk add curl
```


curl 'http://www.artesaniastlaxco_local.com:8000/api/browser_logs' \
  -X POST \
  --data-raw '{"name":"Load home","idBrowser":"ouqulbnaw6g4aaf0p82icp","url":"http://www.artesaniastlaxco_local.com:8000/","browserName":"Firefox","os":"Linux","createdAt":"2023-03-23 03:57:48","lastMoveTime":"2023-03-23 03:40:24","lastMoveName":"Load home","secondsSinceLastMove":1044}'

http://www.artesaniastlaxco_local.com:8000/api/browser_logs?page=1&rows=10
