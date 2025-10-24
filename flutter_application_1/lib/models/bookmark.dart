
class Bookmark {
  final String? id;
  final String title;
  final String url;
  final String? description;
  final List<String>? tags;
  final DateTime? createdAt;

  Bookmark({
    this.id,
    required this.title,
    required this.url,
    this.description,
    this.tags,
    this.createdAt,
  });

  factory Bookmark.fromJson(Map<String, dynamic> json) {
    return Bookmark(
      id: json['id'],
      title: json['title'],
      url: json['url'],
      description: json['description'],
      tags: json['tags'] != null ? List<String>.from(json['tags']) : null,
      createdAt: json['createdAt'] != null ? DateTime.parse(json['createdAt']) : null,
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'title': title,
      'url': url,
      'description': description,
      'tags': tags,
    };
  }
}