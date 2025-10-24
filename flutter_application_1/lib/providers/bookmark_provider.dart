import 'dart:io';

import 'package:flutter/material.dart';
import 'dart:convert';
import 'package:http/http.dart' as http;
import '../models/bookmark.dart';

class BookmarkProvider with ChangeNotifier {
  List<Bookmark> _bookmarks = [];
  bool _isLoading = false;

  final String _baseUrl = Platform.isAndroid
      ? 'http://10.0.2.2:8080/api/v1'
      : 'http://localhost:8080/api/v1';

  List<Bookmark> get bookmarks => _bookmarks;
  bool get isLoading => _isLoading;

  void _setLoading(bool loading) {
    _isLoading = loading;
    notifyListeners();
  }

  Future<void> fetchBookmarks() async {
    _setLoading(true);
    try {
      final response = await http.get(Uri.parse('$_baseUrl/bookmarks'));
      if (response.statusCode == 200) {
        final List<dynamic> data = json.decode(response.body);
        _bookmarks = data.map((item) => Bookmark.fromJson(item)).toList();
      } else {
        // Handle error
        print('Failed to load bookmarks: ${response.statusCode}');
      }
    } catch (e) {
      print('Error fetching bookmarks: $e');
    }
    _setLoading(false);
  }

  Future<void> addBookmark(Bookmark bookmark) async {
    _setLoading(true);
    try {
      final response = await http.post(
        Uri.parse('$_baseUrl/bookmarks/'),
        headers: {'Content-Type': 'application/json'},
        body: json.encode(bookmark.toJson()),
      );
      if (response.statusCode == 201) {
        // Refresh the list after adding
        await fetchBookmarks();
      } else {
        // Handle error
        print('Failed to add bookmark: ${response.statusCode}');
      }
    } catch (e) {
      print('Error adding bookmark: $e');
    }
    _setLoading(false);
  }

  Future<void> searchBookmarks(String query) async {
    if (query.isEmpty) {
      await fetchBookmarks();
      return;
    }
    _setLoading(true);
    try {
      final response = await http.get(Uri.parse('$_baseUrl/bookmarks/search?q=$query'));
      if (response.statusCode == 200) {
        final List<dynamic> data = json.decode(response.body);
        _bookmarks = data.map((item) => Bookmark.fromJson(item)).toList();
      } else {
        // Handle error
        print('Failed to search bookmarks: ${response.statusCode}');
      }
    } catch (e) {
      print('Error searching bookmarks: $e');
    }
    _setLoading(false);
  }

  Future<void> aiSearchBookmarks(String query) async {
    if (query.isEmpty) {
      await fetchBookmarks();
      return;
    }
    _setLoading(true);
    try {
      final response = await http.post(
        Uri.parse('$_baseUrl/bookmarks/ai-search'),
        headers: {'Content-Type': 'application/json'},
        body: json.encode({'query': query}),
      );
      if (response.statusCode == 200) {
        final List<dynamic> data = json.decode(response.body);
        _bookmarks = data.map((item) => Bookmark.fromJson(item)).toList();
      } else {
        // Handle error
        print('Failed to search bookmarks: ${response.statusCode}');
      }
    } catch (e) {
      print('Error searching bookmarks: $e');
    }
    _setLoading(false);
  }

  Future<void> bulkUploadBookmarks(String filePath) async {
    _setLoading(true);
    try {
      var request = http.MultipartRequest(
        'POST',
        Uri.parse('$_baseUrl/bookmarks/bulk-upload'),
      );
      request.files.add(await http.MultipartFile.fromPath('file', filePath));
      var response = await request.send();

      if (response.statusCode == 201) {
        // Refresh the list after uploading
        await fetchBookmarks();
      } else {
        // Handle error
        print('Failed to upload bookmarks: ${response.statusCode}');
      }
    } catch (e) {
      print('Error uploading bookmarks: $e');
    }
    _setLoading(false);
  }
}