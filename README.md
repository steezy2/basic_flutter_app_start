# Rememberly

Rememberly is a bookmarking application that helps you save, organize, and search your bookmarks.

## Overview

This repository contains two main components:

1.  **Flutter Application (`flutter_application_1/`)**: A mobile application for Android and iOS that provides a user interface for managing bookmarks.
2.  **Go Backend Server (`bookmark_server/`)**: A backend server that provides a RESTful API for the Flutter application to interact with.

## How it Works

The Flutter application communicates with the Go backend server to perform actions such as:

*   Fetching the list of saved bookmarks.
*   Adding new bookmarks.
*   Searching for bookmarks by keyword.
*   Performing AI-powered searches on bookmark content.

The backend server is responsible for storing and managing the bookmark data in a MongoDB database. It also includes a web scraper to fetch metadata from bookmarked URLs.

## Getting Started

To run the full application, you need to set up both the backend server and the Flutter application.

### 1. Run the Backend Server

The backend is a Go application located in the `bookmark_server` directory. For detailed instructions on how to run the backend, please refer to the `bookmark_server/README.md` file.

In summary, you will need to have Go and MongoDB installed, and then you can run the server using `make`.

### 2. Run the Flutter Application

The Flutter application is located in the `flutter_application_1` directory. To run the application:

1.  Make sure you have the Flutter SDK installed.
2.  Navigate to the `flutter_application_1` directory.
3.  Install dependencies:
    ```sh
    flutter pub get
    ```
4.  Run the app on a connected device or emulator:
    ```sh
    flutter run
    ```

**Note:** The Flutter application is configured to connect to the backend server at `http://10.0.2.2:8080`. If you are running the backend on a different machine or port, you will need to update the `_baseUrl` in `flutter_application_1/lib/providers/bookmark_provider.dart`. The IP address `10.0.2.2` is typically used by the Android emulator to access the host machine's `localhost`.
