class FormData {
  FormData({required Map<String, String> fields}) : _fields = fields;
  final Map<String, String> _fields;
  Map<String, String> get fields => _fields;
}
