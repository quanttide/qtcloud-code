//! app — 应用生命周期命令与 Provider 客户端。
//!
//! 命令组：create / list / pull / push / validate / run / publish。
//! 对使用者只暴露「应用」，内部按应用绑定的代码库读写草稿；`push` 只写草稿，`publish` 单独动作。

pub mod client;
pub mod commands;
pub mod manifest;

pub use commands::{AppAction, CommonArgs, run_app};
