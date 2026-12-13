# Use the official Python runtime image
FROM python:3.12

# Expose the Django port
EXPOSE 8000

# Create the app directory
RUN mkdir /app

# Set the working directory inside the container
WORKDIR /app

# ARG http_proxy=http://127.0.0.1:2081
# ARG https_proxy=http://127.0.0.1:2081

# Use environment variables for proxy
# ENV http_proxy=${http_proxy}
# ENV https_proxy=${https_proxy}
 
# Set environment variables 
# Prevents Python from writing pyc files to disk
ENV PYTHONDONTWRITEBYTECODE=1
#Prevents Python from buffering stdout and stderr
ENV PYTHONUNBUFFERED=1
 
# Upgrade pip
RUN pip install --upgrade pip
 
# Copy the Django project  and install dependencies
COPY requirements.txt  /app/
 
# run this command to install all dependencies 
RUN pip install --no-cache-dir --trusted-host pypi.org --trusted-host pypi.python.org --trusted-host files.pythonhosted.org -r requirements.txt

 
# Copy the Django project to the container
COPY . /app/
 


# Run Django’s development server
CMD ["python", "manage.py", "runserver", "0.0.0.0:8000"]
