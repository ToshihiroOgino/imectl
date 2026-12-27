local root = vim.fn.fnamemodify(debug.getinfo(1, "S").source:sub(2), ":p:h:h")

local function start(opts)
	local dir = vim.fn.tempname()
	vim.fn.mkdir(dir, "p")
	local child = vim.fn.jobstart({ vim.v.progpath, "--clean", "--embed", "--headless" }, {
		rpc = true,
		env = { IMECTL_BIN = root .. "/tests/stub.sh", IMECTL_STUB_DIR = dir },
	})
	local t = {}

	function t.lua(code, ...)
		return vim.rpcrequest(child, "nvim_exec_lua", code, { ... })
	end
	function t.input(keys)
		vim.rpcrequest(child, "nvim_input", keys)
	end
	function t.set_mode(mode)
		vim.fn.writefile({ mode }, dir .. "/mode", "b")
	end
	function t.calls()
		local path = dir .. "/calls"
		return vim.fn.filereadable(path) == 1 and vim.fn.readfile(path) or {}
	end
	function t.expect(want)
		vim.wait(3000, function()
			return #t.calls() >= #want
		end, 10)
		vim.wait(200)
		local got = t.calls()
		assert(vim.deep_equal(got, want), ("want %s, got %s"):format(vim.inspect(want), vim.inspect(got)))
	end
	function t.stop()
		vim.fn.jobstop(child)
		vim.fn.delete(dir, "rf")
	end

	t.set_mode("ja")
	t.lua(
		[[
			local root, opts = ...
			vim.opt.rtp:prepend(root)
			require("imectl").setup(opts)
		]],
		root,
		opts
	)
	local ready = vim.wait(3000, function()
		return t.lua([[return (pcall(vim.api.nvim_get_autocmds, { group = "imectl" }))]])
	end, 10)
	assert(ready, "setup did not finish")
	return t
end

local tests = {
	{
		"leaving Insert mode switches to en",
		{},
		function(t)
			t.input("i<Esc>")
			t.expect({ "en" })
		end,
	},
	{
		"Esc in Normal mode switches to en",
		{},
		function(t)
			t.input("<Esc>")
			t.expect({ "en" })
		end,
	},
	{
		"an <Esc><Esc> mapping switches to en and still runs",
		{},
		function(t)
			t.lua([[vim.keymap.set("n", "<Esc><Esc>", "<Cmd>let g:mapped = 1<CR>")]])
			t.input("<Esc><Esc>")
			t.expect({ "en" })
			assert(t.lua("return vim.g.mapped") == 1, "the mapping did not run")
		end,
	},
	{
		"normal_esc = false disables only Esc in Normal mode",
		{ normal_esc = false },
		function(t)
			t.input("<Esc>")
			t.expect({})
			t.input("i<Esc>")
			t.expect({ "en" })
		end,
	},
	{
		"restore = true restores ja",
		{ restore = true },
		function(t)
			t.input("i<Esc>")
			t.expect({ "en" })
			t.input("i")
			t.expect({ "en", "ja" })
		end,
	},
	{
		"restore = true restores ja after pressing Esc twice",
		{ restore = true },
		function(t)
			t.input("i<Esc><Esc>")
			t.expect({ "en" })
			t.input("i")
			t.expect({ "en", "ja" })
		end,
	},
	{
		"restore = true restores ja after entering the command line right away",
		{ restore = true },
		function(t)
			t.input("i<Esc>:<Esc>")
			t.expect({ "en" })
			t.input("i")
			t.expect({ "en", "ja" })
		end,
	},
	{
		"restore = true restores ja after gaining focus right away",
		{ restore = true },
		function(t)
			t.lua([[vim.keymap.set("n", "<F2>", "<Cmd>doautocmd FocusGained<CR>")]])
			t.input("i<Esc><F2>")
			t.expect({ "en" })
			t.input("i")
			t.expect({ "en", "ja" })
		end,
	},
	{
		"restore = true restores ja after leaving Insert mode twice in a row",
		{ restore = true },
		function(t)
			t.input("i<Esc>")
			vim.wait(50)
			t.input("i<Esc>")
			t.expect({ "en" })
			t.input("i")
			t.expect({ "en", "ja" })
		end,
	},
}

local failed = false
for _, case in ipairs(tests) do
	local name, opts, run = unpack(case)
	local t
	local ok, err = xpcall(function()
		t = start(opts)
		run(t)
	end, debug.traceback)
	if t then
		t.stop()
	end
	failed = failed or not ok
	print((ok and "ok   " or "FAIL ") .. name .. (ok and "" or "\n" .. err))
end
os.exit(failed and 1 or 0)
