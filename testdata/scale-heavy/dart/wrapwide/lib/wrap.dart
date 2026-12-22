import 'wide.dart';

int calls = 0;

typedef Handler = void Function(W0);

Handler wrap0(Handler next) {
  return (W0 r) {
    calls++;
    next(r);
  };
}

Handler wrap1(Handler next) {
  return (W0 r) {
    calls++;
    next(r);
  };
}

Handler wrap2(Handler next) {
  return (W0 r) {
    calls++;
    next(r);
  };
}

Handler wrap3(Handler next) {
  return (W0 r) {
    calls++;
    next(r);
  };
}

Handler drop(Handler next) {
  return (W0 r) {
    next(new_wide());
  };
}

Handler build0(Handler h) => wrap0(build1(h));

Handler build1(Handler h) => wrap1(build2(h));

Handler build2(Handler h) => wrap2(build3(h));

Handler build3(Handler h) => wrap3(h);

Handler cbuild0(Handler h) => wrap0(cbuild1(h));

Handler cbuild1(Handler h) => wrap1(cbuild2(h));

Handler cbuild2(Handler h) => drop(cbuild3(h));

Handler cbuild3(Handler h) => wrap3(h);

typedef s_Handler = void Function(s_W0);

s_Handler s_wrap0(s_Handler next) {
  return (s_W0 r) {
    calls++;
    next(r);
  };
}

s_Handler s_wrap1(s_Handler next) {
  return (s_W0 r) {
    calls++;
    next(r);
  };
}

s_Handler s_wrap2(s_Handler next) {
  return (s_W0 r) {
    calls++;
    next(r);
  };
}

s_Handler s_wrap3(s_Handler next) {
  return (s_W0 r) {
    calls++;
    next(r);
  };
}

s_Handler s_drop(s_Handler next) {
  return (s_W0 r) {
    next(s_new_wide());
  };
}

s_Handler s_build0(s_Handler h) => s_wrap0(s_build1(h));

s_Handler s_build1(s_Handler h) => s_wrap1(s_build2(h));

s_Handler s_build2(s_Handler h) => s_wrap2(s_build3(h));

s_Handler s_build3(s_Handler h) => s_wrap3(h);

s_Handler s_cbuild0(s_Handler h) => s_wrap0(s_cbuild1(h));

s_Handler s_cbuild1(s_Handler h) => s_wrap1(s_cbuild2(h));

s_Handler s_cbuild2(s_Handler h) => s_drop(s_cbuild3(h));

s_Handler s_cbuild3(s_Handler h) => s_wrap3(h);
