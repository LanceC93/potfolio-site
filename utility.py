import requests
import json

OPTIONS = ["1) GET all posts", "2) GET all software", "3) GET post by ID", "4) GET update by POSTID", "5) GET software by ID", "6) POST new post", "7) POST new software", "8) POST an update", "q) QUIT"]
URL = "http://localhost:8080/posts"

def get_posts():
    response = requests.get(URL)

    if response.status_code == 200:
        print(response.json())
    else:
        print(f'Failed: {response.status_code}')
        print(response.text)

def get_soft():
    response = requests.get(f'{URL}/software')

    if response.status_code == 200:
        print(response.json())
    else:
        print(f'Failed: {response.status_code}')
        print(response.text)

def get_post_by_id():
    id = input("ID: ")
    response = requests.get(f'{URL}/{id}')

    if response.status_code == 200:
        print(response.json())
    else:
        print(f'Failed: {response.status_code}')
        print(response.text)

def get_soft_by_id():
    id = input("ID: ")
    response = requests.get(f'{URL}/software/{id}')

    if response.status_code == 200:
        print(response.json())
    else:
        print(f'Failed: {response.status_code}')
        print(response.text)


def get_updates():
    id = input("Post ID: ")
    response = requests.get(f'{URL}/{id}/update')

    if response.status_code == 200:
        print(response.json())
    else:
        print(f'Failed: {response.status_code}')
        print(response.text)


def new_post():
    title = input("Title: ")
    body = input("Body: ")
    link = input("Link: ")
    soft_input = input("Software Used (seperate by ,): ")
    split = soft_input.split(',')
    softs = [int(s.strip()) for s in split]
    print(softs)
    value = {"title": title, "body": body, "link": link, "software_id": softs}
    response = requests.post(URL, json=value)

    if response.status_code == 201:
        print(response.json())
    else:
        print(f'Failed: {response.status_code}')
        print(response.text)

def new_update():
    id = input("Post ID: ")
    body = input("Body: ")
    value = {"Body": body}
    response = requests.post(f'{URL}/{id}/update', json=value)

    if response.status_code == 201:
        print(response.json())
    else:
        print(f'Failed: {response.status_code}')
        print(response.text)

def new_soft():
    name = input("Name: ")
    icon = input("Icon: ")
    value = {"name": name, "icon": icon}
    response = requests.post(f'{URL}/software', json=value)

    if response.status_code == 201:
        print(response.json())
    else:
        print(f'Failed: {response.status_code}')
        print(response.text)


def main():
    print("How can I help?")
    for i in OPTIONS:
        print(i)
    while(True):
        selection = input("\nOption: ")

        match selection:
            case "1":
                get_posts()
            case "2":
                get_soft()
            case "3":
                get_post_by_id()
            case "4":
                get_updates()
            case "5":
                get_soft_by_id()
            case "6":
                new_post()
            case "7":
                new_soft()
            case "8":
                new_update()
            case "q":
                return
            case _:
                print("Invalid Option.")
                
if __name__ == "__main__":
    main()
