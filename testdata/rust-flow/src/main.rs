mod assign_op;
mod container_note;
mod coroutine;
mod derive_clone;
mod drop_scrutinee;
mod elem_const;
mod elem_field;
mod elem_other_field;
mod event_bus;
mod fmt_dyn;
mod fn_field;
mod fn_list;
mod fn_vec;
mod fn_value;
mod lazy_bool;
mod method_overwrite;
mod mpsc;
mod mutex;
mod overwritten_field;
mod overwritten_string;
mod ref_mut;
mod ref_mut_variants;
mod rec_path;
mod slice;
mod thread;
mod try_op;
mod unmodeled;

pub fn source() -> i64 {
    7
}

pub fn sink(_v: i64) {}

pub fn source_str() -> String {
    String::from("7")
}

pub fn sink_str(_v: String) {}

fn main() {
    rec_path::id_name();
    rec_path::id_other();
    try_op::try_ok();
    try_op::try_err();
    try_op::try_some();
    try_op::try_ok_clean();
    assign_op::add_assign_ref();
    assign_op::for_array_sum();
    assign_op::for_array_sum_clean();
    slice::slice_of_array();
    slice::slice_of_array_clean();
    unmodeled::union_other_field();
    unmodeled::union_other_field_clean();
    unmodeled::asm_writes_through_pointer();
    mutex::direct();
    mutex::clone_alias();
    mutex::in_closure();
    mutex::in_thread();
    mutex::in_thread_other_clean();
    mutex::through_function();
    mutex::through_function_clean();
    mutex::method_clone_in_closure();
    thread::spawn_join();
    thread::spawn_join_clean();
    thread::spawn_join_drops_captured();
    thread::scope_spawn_join();
    thread::scope_ret();
    thread::scope_spawn_clean();
    thread::scope_spawn_drops_captured();
    coroutine::block_argument();
    coroutine::block_variable();
    coroutine::await_in_block();
    coroutine::async_fn_future();
    coroutine::block_drops_captured();
    lazy_bool::and_left();
    lazy_bool::or_left();
    lazy_bool::derived_eq_first_field();
    lazy_bool::and_clean();
    overwritten_field::overwritten_clean(1);
    overwritten_field::overwritten_after_call(1);
    overwritten_field::overwritten_after_closure(1);
    overwritten_string::overwritten_clone_clean();
    overwritten_string::overwritten_len_clean();
    overwritten_string::overwritten_param_clean(source_str());
    ref_mut::ref_mut_int_overwritten();
    ref_mut::ref_mut_string_overwritten();
    ref_mut::ref_mut_overwritten_on_one_branch(true);
    ref_mut_variants::variant_other_arm_kept();
    ref_mut_variants::variant_other_arm_kept_through_ref();
    ref_mut_variants::variant_same_arm_overwritten();
    ref_mut_variants::variant_write_in_other_arm();
    overwritten_string::clone_before_overwrite();
    overwritten_string::clone_without_overwrite();
    overwritten_string::push_after_overwrite();
    overwritten_string::overwritten_in_loop();
    lazy_bool::guard_written_clean();
    elem_field::iter_mut_field();
    elem_field::iter_mut_in_callee();
    elem_field::held_reference();
    elem_field::iter_mut_other_clean();
    elem_field::held_reference_other_clean();
    elem_field::iter_mut_for_each();
    elem_field::for_in_mut_ref();
    elem_field::cloned_copy_clean();
    elem_other_field::for_mut_ref_same_field();
    elem_other_field::for_mut_ref_other_field();
    elem_other_field::iter_mut_same_field();
    elem_other_field::iter_mut_other_field();
    elem_other_field::values_mut_same_field();
    elem_other_field::values_mut_other_field();
    fmt_dyn::dyn_ref();
    fmt_dyn::dyn_send();
    fmt_dyn::dyn_mut();
    fmt_dyn::dyn_other_trait_clean();
    fmt_dyn::dyn_display_clean();
    fmt_dyn::fmt_table_generic();
    fmt_dyn::fmt_table_trait_clean();
    fn_list::through_list();
    mpsc::send_recv();
    mpsc::clone_send();
    mpsc::other_channel_clean();
    mpsc::send_in_function();
    mpsc::send_in_function_clean();
    mpsc::send_in_thread();
    mpsc::send_in_thread_clean();
    mpsc::send_in_closure();
    mpsc::send_by_value();
    method_overwrite::method_overwrite_clean(1);
    method_overwrite::method_overwrite_flow(1);
    method_overwrite::method_overwrite_conditional(true);
    method_overwrite::method_overwrite_string_clean(String::new());
    method_overwrite::method_overwrite_by_value();
    elem_const::literal_first();
    elem_const::literal_other_clean();
    elem_const::written_second();
    elem_const::written_other_clean();
    elem_const::const_param_first();
    elem_const::const_param_other_clean();
    elem_const::rest_first();
    elem_const::rest_last();
    elem_const::rest_first_other_clean();
    elem_const::rest_last_other_clean();
    elem_const::string_second();
    elem_const::string_first_clean();
    elem_const::index_mut_written();
    event_bus::vec_push_other_field();
    event_bus::vec_macro_other_field();
    event_bus::box_new_other_field();
    event_bus::channel_other_field();
    event_bus::vec_push_same_field();
    event_bus::channel_same_field();
    event_bus::array_literal_other_field_clean();
    event_bus::function_builds_other_field_clean();
    event_bus::guard_field();
    event_bus::guard_vec();
    event_bus::guard_list();
    event_bus::dyn_every_impl();
}
