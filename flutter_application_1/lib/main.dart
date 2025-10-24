import 'dart:async';
// import 'dart:io' show Platform;
// import 'package:flutter/foundation.dart' show kIsWeb;
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
// import 'package:receive_sharing_intent/receive_sharing_intent.dart' deferred as receive_sharing_intent;
import 'providers/bookmark_provider.dart';
import 'screens/home_screen.dart';
import 'screens/add_bookmark_screen.dart';

void main() {
  runApp(MyApp());
}

class MyApp extends StatefulWidget {
  const MyApp({super.key});

  @override
  _MyAppState createState() => _MyAppState();
}

class _MyAppState extends State<MyApp> {
  // StreamSubscription? _intentDataStreamSubscription;
  final _navigatorKey = GlobalKey<NavigatorState>();

  @override
  void initState() {
    super.initState();
    // _initSharing();
  }

  // Future<void> _initSharing() async {
  //   // Only initialize sharing intent handling on mobile platforms
  //   if (!kIsWeb && (Platform.isAndroid || Platform.isIOS)) {
  //     // Load the library
  //     await receive_sharing_intent.loadLibrary();
  //
  //     // For sharing or opening urls/text coming from outside the app while it is in the memory
  //     _intentDataStreamSubscription = receive_sharing_intent.ReceiveSharingIntent.getTextStream().listen((String value) {
  //       _handleSharedText(value);
  //     }, onError: (err) {
  //       print("getLinkStream error: $err");
  //     });
  //
  //     // For sharing or opening urls/text coming from outside the app while it is closed
  //     receive_sharing_intent.ReceiveSharingIntent.getInitialText().then((String? value) {
  //       if (value != null) {
  //         _handleSharedText(value);
  //       }
  //     });
  //   }
  // }

  // void _handleSharedText(String sharedText) {
  //   _navigatorKey.currentState?.push(
  //     MaterialPageRoute(
  //       builder: (context) => AddBookmarkScreen(initialUrl: sharedText),
  //     ),
  //   );
  // }

  @override
  void dispose() {
    // _intentDataStreamSubscription?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return ChangeNotifierProvider(
      create: (context) => BookmarkProvider(),
      child: MaterialApp(
        navigatorKey: _navigatorKey,
        title: 'Bookmark App',
        theme: ThemeData(
          primarySwatch: Colors.blue,
          visualDensity: VisualDensity.adaptivePlatformDensity,
        ),
        home: HomeScreen(),
      ),
    );
  }
}