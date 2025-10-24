import 'package:flutter/material.dart';
import '../models/bookmark.dart';

class BookmarkListItem extends StatelessWidget {
  final Bookmark bookmark;

  const BookmarkListItem({super.key, required this.bookmark});

  @override
  Widget build(BuildContext context) {
    return Card(
      margin: const EdgeInsets.symmetric(horizontal: 8.0, vertical: 4.0),
      child: ListTile(
        title: Text(bookmark.title),
        subtitle: Text(bookmark.url),
        onTap: () {
          // TODO: Implement what happens when a bookmark is tapped, e.g., open in a browser
        },
      ),
    );
  }
}
