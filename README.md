# Gator RSS

## About
Gator is a locally run multi-user RSS CLI application. There's no server (other than the database), but it still maintains multi-user functionality by tracking multiple users and which feeds they follow to give a tailored experience tracking and browsing experience.

RSS feeds are a way for websites to publish updates to their content. You can use this project to keep up with your favorite blogs, news sites, podcasts, and more!

## Setup and Install  
### Install Go
GatorRss is built in Golang and is not compiled for distribution. In order to install GatorRss Golang also known as Go must be installed on your computer.

- [Install Golang](https://go.dev/doc/install)

### Configure Database

Gator RSS uses  [PostgreSQL](https://www.postgresql.org/) to store and query data.

- [Install Postgres](https://www.postgresql.org/download/) ***OR***
- macOS with brew: 
    ```
    brew install postgresql@15
    ```
- Linux / WSL (Debian):  
    ```
    sudo apt update  
    sudo apt install postgresql postgresql-contrib
    ```
    if running on Linux / WSL update the postgres password filling in your desired password in NEWPASSWORD
    ```
    sudo passwd NEWPASSWORD
    ```

Before being able to use GatorRss you must set up a corresponding database in Postgress. 
1. Start the Postgres server in the background
    - Mac: ```brew services start postgresql@15```
    - Linux: ```sudo service postgresql start```
2. Log onto your local postgres application using the psql shell:
    - Mac: ```psql postgres```
    - Linux: ```sudo -u postgres psql```
3. Create a new database named gator:
    ```
    CREATE DATABASE gator;
    ```
4. Connect to the new database:
    ```
    \c gator
    ```
5. Set the user password (Linux / WSL only)  
    *substitute NEWPASSWORD with desired password.
    ```
    ALTER USER postgres PASSWORD 'NEWPASSWORD';
    ```
    Before, we altered the system user's password, now we're altering the database user's password.



### Run Goose Migrations 
Gator uses [Goose](https://github.com/pressly/goose), for database migration tool written in Go. 

1. Run the command below in any terminal
    ```
    go install github.com/pressly/goose/v3/cmd/goose@latest
    ```
2. In a command terminal navigate to the root of the GatorRss project From there navigate to ```/sql/schema``` then run the command below. if you are unsure what your connection string looks like refer to the Configure Database section above.
    - Mac:
        ```
        goose postgres "postgres://USERNAME:@localhost:5432/gator" up
        ```
    - Linux / WSL (password from last section, username is postgres unless intentionally changed):
        ```
        goose postgres "postgress://postgres:PASSWORD@localhost:5432/gator" up
        ```

### Setup GatorConfig
Manually create a config file in your home directory, ~/.gatorconfig.json, with the following content copy in the connection string used in the goose migration step above (aka the text in quotes following ***goose postgres*** and before ***up***):
```
{"db_url":"CONNECTION STRING?sslmode=disable"}
```

### Install GatorRss
 Navigate to the root folder of the cloned GatorRss repository and run the command below which will install GatorRss as a application accessible from any location on your computer.  

    ```
    go install .
    ```

## Using GatorRss 

## Command List
GatorRss commands are not case sensitive. All commands are run through the terminal follow ```GatorRss``` for example ```GatorRss Login *username```

- **Login *username*:**  
    Login under the given name.

- **Register *username*:**  
    Register a user under the given name.

- **Users:**  
    Report all registered users.

- **Agg *Refresh lapse*:**  
    Aggregate posts from all registered feeds. Refresh Lapse is time in seconds between checking for new feeds. ```ctr + c``` in terminal to stop refresh.

- **AddFeed *Url*:**  
    Register a feed at the given Url the user who adds the feed automatically follows it as well.

- **Feeds:**  
    List all feeds being monitored by GatorRss.

- **Follow *Url*:**
    Record user as following posts listed under the given feed. User will be able to browse all posts going back to when Gator first began tracking the feed.

- **Following:**  
    List all feeds that user is currently following.

- **Unfollow *Url*:**  
    Unfollows the given feed for the logged in user.

- **Browse *number* (argument is optional):**  
    List most recent feed posts that the logged in user is subscribed to. By default 2 posts will be displayed. When a number argument is provided that many posts will be displayed.

- **Reset:**  
    Clear registered users, feeds and posts from the database.

## Future Improvements
- Delete user command
- Feeds are deleted only after all users have unfollowed the given feed. Presently if the user who registered the feed is removed from the database all the feed would be removed regardless if other users follow it.
- Add sorting and filtering options to the browse command
- Add pagination to the browse command
- Add concurrency to the agg command so that it can fetch more frequently
- Add a search command that allows for fuzzy searching of posts
- Add bookmarking or liking posts
- Add a TUI that allows you to select a post in the terminal and view it in a more readable format (either in the terminal or open in a browser)
- Add an HTTP API (and authentication/authorization) that allows other users to interact with the service remotely
- Write a service manager that keeps the agg command running in the background and restarts it if it crashes