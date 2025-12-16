# Практическая работа 8
## Работа с MongoDB
### Выполнил Сотников М.Е. ЭФМО-01-25

Данная работа позволяет понять базовые принципы документной БД MongoDB (документ, коллекция, BSON, _id:ObjectID), научиться подключаться к MongoDB 
из Go с использованием официального драйвера.
Создать коллекцию, индексы и реализовать CRUD для одной сущности (например, notes).
Отработать фильтрацию, пагинацию, обновления (в т.ч. частичные), удаление и обработку ошибок.

Поднятие контейнера с Mongo:    

<img width="1160" height="448" alt="DockerUp" src="https://github.com/user-attachments/assets/8b5376f6-2e71-4bc0-b823-249bd2beeea0" />    

<img width="1149" height="179" alt="DockerUp2" src="https://github.com/user-attachments/assets/57d27a2e-5899-4845-8cb0-0a901564a854" />    

## CRUD-операции

Тест добавления (Create) заметки:    

<img width="1280" height="588" alt="ДобавленнаяЗаметка" src="https://github.com/user-attachments/assets/4e70bf2b-c62a-4dcd-a4ef-0a1100c62012" />    

Получение (Read) добавленной заметки:    

<img width="1280" height="570" alt="GetNote" src="https://github.com/user-attachments/assets/66476d24-04e7-4b1f-8757-f7c33ac33fa6" />  

Получение (Read) добавленной заметки по ID:    

<img width="1280" height="579" alt="NoteWithId" src="https://github.com/user-attachments/assets/656086a0-00a6-4c0e-bc1d-73bb34a9e4b6" />    

Изменение (Update) заметки:

<img width="1280" height="588" alt="PATCHNote" src="https://github.com/user-attachments/assets/9aa13f4f-172f-4aab-9ad4-9e6f0310e0f8" />   

Удаление (Delete) заметки:

<img width="1280" height="505" alt="DELETENote" src="https://github.com/user-attachments/assets/46826812-5e4f-4137-bb76-04ca9a59b7fc" />     

<img width="1280" height="512" alt="GetNotExist" src="https://github.com/user-attachments/assets/71f0a97a-da50-495d-b424-72dc7657b2f8" />    

Тестировка:

<img width="661" height="290" alt="Test" src="https://github.com/user-attachments/assets/99f1562a-0cfa-4b9d-99b6-be294adb696d" />    

## Выводы  

* В реляционных БД данные хранятся в жестких таблицах, в MongoDB данные хранятся в BSON-документах.
* _id - первичный ключ документа, ObjectID — это стандартный 12-байтовый тип данных для _id. *(Пример - ObjectId("6633c9a5b4e3e8a5c8a8f8b1"))*
* **C**reate - InsertOne(Many), **R**ead - FindOne, **U**pdate - UnpdateOne, UpdateMany, PeplaceOne; **D**elete - DeleteOne, DeleteMany.















