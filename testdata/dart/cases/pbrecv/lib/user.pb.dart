// A message as protoc_plugin generates it for `message User { string name = 1; string email = 2; }`: a getter and a setter
// give the runtime the index of the field (0, 1), not its tag number (1, 2).
import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

class User extends $pb.GeneratedMessage {
  factory User({$core.String? name, $core.String? email}) {
    final result = create();
    if (name != null) result.name = name;
    if (email != null) result.email = email;
    return result;
  }

  User._();

  factory User.fromBuffer($core.List<$core.int> data) =>
      create()..mergeFromBuffer(data);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo('User',
      createEmptyInstance: create)
    ..aOS(1, 'name')
    ..aOS(2, 'email')
    ..hasRequiredFields = false;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.override
  User createEmptyInstance() => create();

  @$core.override
  User clone() => User()..mergeFromMessage(this);

  @$core.override
  User copyWith(void Function(User) updates) =>
      super.copyWith((message) => updates(message as User)) as User;

  static User create() => User._();

  @$pb.TagNumber(1)
  $core.String get name => $_getSZ(0);
  @$pb.TagNumber(1)
  set name($core.String value) => $_setString(0, value);

  @$pb.TagNumber(2)
  $core.String get email => $_getSZ(1);
  @$pb.TagNumber(2)
  set email($core.String value) => $_setString(1, value);

  // not generated: an index that is not a constant
  $core.String at($core.int i) => $_getSZ(i);
  void putAt($core.int i, $core.String value) => $_setString(i, value);
}
