import mysql.connector as mysql

DB_NAME = __import__("os").environ.get("DB_NAME", "farsiaid")
DB_USER = __import__("os").environ.get("DB_USER", "postgres")
DB_PASSWORD = __import__("os").environ.get("DB_PASSWORD", "")
DB_HOST = __import__("os").environ.get("DB_HOST", "localhost")
DB_PORT = __import__("os").environ.get("DB_PORT", "5432")
DB_URL = __import__("os").environ.get("DATABASE_URL", "")

def create_db_connection(DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME):
    mydb = None
    try:
        mydb = mysql.connect(
            host=DB_HOST,
            port=DB_PORT,
            user=DB_USER,
            password=DB_PASSWORD,
            database=DB_NAME, 
        )
        print("Connection to MySQL DB successful")
    except Exception as e:
        print(f"The error '{e}' occurred")
    finally:
        print("JUST PRINT")
    print("IAM", mydb)
    return mydb

