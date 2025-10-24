import 'package:file_picker/file_picker.dart';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../providers/bookmark_provider.dart';
import '../widgets/bookmark_list_item.dart';
import 'add_bookmark_screen.dart';

class HomeScreen extends StatefulWidget {
  const HomeScreen({super.key});

  @override
  _HomeScreenState createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  final TextEditingController _searchController = TextEditingController();
  bool _isAiSearchEnabled = false;

  @override
  void initState() {
    super.initState();
    // Fetch initial bookmarks
    WidgetsBinding.instance.addPostFrameCallback((_) {
      Provider.of<BookmarkProvider>(context, listen: false).fetchBookmarks();
    });
  }

  @override
  void dispose() {
    _searchController.dispose();
    super.dispose();
  }

  void _onSearch(String query) {
    if (_isAiSearchEnabled) {
      Provider.of<BookmarkProvider>(context, listen: false).aiSearchBookmarks(query);
    } else {
      Provider.of<BookmarkProvider>(context, listen: false).searchBookmarks(query);
    }
  }

  void _pickFile() async {
    FilePickerResult? result = await FilePicker.platform.pickFiles();

    if (result != null) {
      Provider.of<BookmarkProvider>(context, listen: false).bulkUploadBookmarks(result.files.single.path!);
    } else {
      // User canceled the picker
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: Row(
          children: [
            Image.asset(
              'assets/logo.png',
              height: 32, // Adjust the height as needed
            ),
            SizedBox(width: 8),
            Text('Bookmarks'),
          ],
        ),
        actions: [
          IconButton(
            icon: Icon(Icons.upload_file),
            onPressed: _pickFile,
          ),
        ],
      ),
      body: Column(
        children: [
          Padding(
            padding: const EdgeInsets.all(8.0),
            child: Column(
              children: [
                TextField(
                  controller: _searchController,
                  decoration: InputDecoration(
                    labelText: 'Search',
                    border: OutlineInputBorder(),
                    prefixIcon: Icon(Icons.search),
                  ),
                  onSubmitted: _onSearch,
                ),
                CheckboxListTile(
                  title: Text('AI-Powered Search'),
                  value: _isAiSearchEnabled,
                  onChanged: (value) {
                    setState(() {
                      _isAiSearchEnabled = value!;
                    });
                  },
                ),
              ],
            ),
          ),
          Expanded(
            child: Consumer<BookmarkProvider>(
              builder: (context, provider, child) {
                if (provider.isLoading) {
                  return Center(child: CircularProgressIndicator());
                }
                if (provider.bookmarks.isEmpty) {
                  return Center(child: Text('No bookmarks found.'));
                }
                return ListView.builder(
                  itemCount: provider.bookmarks.length,
                  itemBuilder: (context, index) {
                    return BookmarkListItem(bookmark: provider.bookmarks[index]);
                  },
                );
              },
            ),
          ),
        ],
      ),
      floatingActionButton: FloatingActionButton(
        onPressed: () {
          Navigator.of(context).push(MaterialPageRoute(builder: (context) => AddBookmarkScreen()));
        },
        child: Icon(Icons.add),
      ),
    );
  }
}