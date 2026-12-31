// An abstract field has no storage: a read (a write) of it through the type that declares it runs what implements it, a
// getter (setter) or a field. A function named via... must have a finding and one named ctrl... must not.
// (cmd/rivus/dart_abstractfield_test.go)
import 'lib.dart';

// implemented by a getter
abstract class IGet {
  abstract final String data;
  abstract final String other;
}

class CGet implements IGet {
  final String _a;
  final String _b;
  CGet(this._a, this._b);
  String get data => _a;
  String get other => _b;
}

void viaGetter() {
  final IGet x = CGet(source(), 'k');
  sink(x.data);
}

void ctrlGetter() {
  final IGet x = CGet(source(), 'k');
  sink(x.other);
}

// implemented by a field
abstract class IField {
  abstract final String data;
  abstract final String other;
}

class CField implements IField {
  final String data;
  final String other;
  CField(this.data, this.other);
}

void viaField() {
  final IField x = CField(source(), 'k');
  sink(x.data);
}

void ctrlField() {
  final IField x = CField(source(), 'k');
  sink(x.other);
}

// implemented by both: the value of each is read
abstract class IMix {
  abstract final String data;
}

class MixGetter implements IMix {
  String get data => source();
}

class MixField implements IMix {
  final String data;
  MixField(this.data);
}

String readMix(IMix x) => x.data;

void viaBothGetter() {
  sink(readMix(MixGetter()));
}

abstract class IMix2 {
  abstract final String data;
}

class Mix2Getter implements IMix2 {
  String get data => 'k';
}

class Mix2Field implements IMix2 {
  final String data;
  Mix2Field(this.data);
}

void viaBothField() {
  final IMix2 x = Mix2Field(source());
  sink(x.data);
}

// implemented by a field that the header of a primary constructor declares
abstract class IPrimary {
  abstract final String data;
}

class PrimaryGetter implements IPrimary {
  String get data => 'k';
}

class PrimaryField(final String data) implements IPrimary;

void viaPrimary() {
  final IPrimary x = PrimaryField(source());
  sink(x.data);
}

// a field that is taken by `extends`, by a class that implements the type
abstract class IExt {
  abstract final String data;
}

class ExtBase {
  final String data;
  ExtBase(this.data);
}

class ExtImpl extends ExtBase implements IExt {
  ExtImpl(super.data);
}

// (a getter beside it, so that the read is a call and the field that is taken must be among what it calls)
class ExtOther implements IExt {
  String get data => 'k';
}

void viaExtends() {
  final IExt x = ExtImpl(source());
  sink(x.data);
}

// a field and a getter that are taken from a mixin
abstract class IWithField {
  abstract final String data;
}

mixin DataField {
  final String data = source();
}

class WithField with DataField implements IWithField {}

class WithFieldOther implements IWithField {
  String get data => 'k';
}

void viaMixinField() {
  final IWithField x = WithField();
  sink(x.data);
}

abstract class IWithGetter {
  abstract final String data;
}

mixin DataGetter {
  String get data => source();
}

class WithGetter with DataGetter implements IWithGetter {}

void viaMixinGetter() {
  final IWithGetter x = WithGetter();
  sink(x.data);
}

// the same with a getter that is declared as one, not as an abstract field
abstract class IDeclared {
  String get data;
}

class DeclaredImpl extends ExtBase implements IDeclared {
  DeclaredImpl(super.data);
}

class DeclaredOther implements IDeclared {
  String get data => 'k';
}

void viaDeclaredExtends() {
  final IDeclared x = DeclaredImpl(source());
  sink(x.data);
}

// a getter of a class that `extends` the class that declares the field
abstract class ABase {
  abstract final String data;
}

class AImpl extends ABase {
  String get data => source();
}

void viaAbstractBase() {
  final ABase x = AImpl();
  sink(x.data);
}

// a field that a class inherits and declares again as `abstract`: the inherited field is what implements it, also beside a
// getter of an unrelated class
class RedeclBase {
  final String data;
  RedeclBase(this.data);
}

class Redecl extends RedeclBase {
  Redecl(super.data);
  abstract final String data;
}

class RedeclOther {
  String get data => 'k';
}

class RedeclGetter extends RedeclOther implements Redecl {}

void viaRedeclared() {
  final Redecl x = Redecl(source());
  sink(x.data);
}

// a class with a `noSuchMethod` whose fields implement getters has a body for each: a read of one is still of the field
// alone, so a captured object keeps its fields apart
abstract class INsm {
  String get data;
  String get other;
  void m();
}

class CNsm implements INsm {
  final String data;
  final String other;
  CNsm(this.data, this.other);
  noSuchMethod(Invocation i) => null;
}

String Function() keptData(CNsm r) => () => r.data;
String Function() keptOther(CNsm r) => () => r.other;

void viaNsm() {
  sink(keptData(CNsm(source(), 'k'))());
}

void ctrlNsm() {
  sink(keptOther(CNsm(source(), 'k'))());
}

// a write, implemented by a setter
abstract class ISet {
  abstract String data;
}

class CSet implements ISet {
  String get data => 'k';
  set data(String v) {
    sink(v);
  }
}

void viaSetter() {
  final ISet x = CSet();
  x.data = source();
}

// a write, implemented by a field
abstract class IStore {
  abstract String data;
  abstract String other;
}

class CStore implements IStore {
  String data = '';
  String other = '';
}

void viaStore() {
  final IStore x = CStore();
  x.data = source();
  sink(x.data);
}

void ctrlStore() {
  final IStore x = CStore();
  x.data = source();
  sink(x.other);
}

// nothing that is read implements the type: what is stored in the field is still read back
abstract class INone {
  abstract String data;
}

void viaNoImpl(INone x) {
  x.data = source();
  sink(x.data);
}

void main() {
  viaGetter();
  ctrlGetter();
  viaField();
  ctrlField();
  viaBothGetter();
  viaBothField();
  viaPrimary();
  viaExtends();
  viaMixinField();
  viaMixinGetter();
  viaDeclaredExtends();
  viaAbstractBase();
  viaRedeclared();
  viaNsm();
  ctrlNsm();
  viaSetter();
  viaStore();
  ctrlStore();
}
