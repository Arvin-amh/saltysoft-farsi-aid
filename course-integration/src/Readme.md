
We used django as the backend for this service. The backend is a REST API that is used by the frontend to register ads and get the ads.

## Installation

First thing first, install the requirements:

```bash
pip install -r requirements.txt
```

## Usage

To run this project simply run the following command:

```bash
python manage.py runserver
```

Then open your browser and go to `http://localhost:8000/` to see the project.



Then add the following line:

```python

DB_NAME = __import__("os").environ.get("DB_NAME", "farsiaid")
DB_USER = __import__("os").environ.get("DB_USER", "postgres")
DB_PASSWORD = __import__("os").environ.get("DB_PASSWORD", "")
DB_HOST = __import__("os").environ.get("DB_HOST", "localhost")
DB_PORT = __import__("os").environ.get("DB_PORT", "5432")
