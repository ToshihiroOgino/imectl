local M = {}

local root = vim.fn.fnamemodify(debug.getinfo(1, "S").source:sub(2), ":p:h:h:h")

local function install_command()
	if vim.fn.has("win32") == 1 then
		return {
			"powershell",
			"-NoProfile",
			"-ExecutionPolicy",
			"Bypass",
			"-File",
			root .. "/scripts/install.ps1",
		}
	end
	return { root .. "/scripts/install.sh" }
end

local function register(bin, opts)
	local group = vim.api.nvim_create_augroup("imectl", { clear = true })
	local saved
	local pending_saves = 0

	local function run(...)
		pcall(vim.system, { bin, ... }, {}, function() end)
	end
	local function switch_to_en()
		if pending_saves == 0 then
			run("set", "en")
		end
	end
	local function restore_enabled()
		if vim.b.imectl_restore ~= nil then
			return vim.b.imectl_restore
		end
		return opts.restore
	end
	local function in_insert()
		return vim.fn.mode():match("^[iR]") ~= nil
	end

	vim.api.nvim_create_autocmd("InsertLeave", {
		group = group,
		callback = function()
			if not restore_enabled() then
				saved = nil
				run("set", "en")
				return
			end
			local started = pcall(vim.system, { bin, "get" }, { text = true }, function(res)
				pending_saves = pending_saves - 1
				local state = vim.trim(res.stdout or "")
				if state == "ja" or state == "en" then
					saved = state
				end
				vim.schedule(function()
					if not in_insert() then
						switch_to_en()
					end
				end)
			end)
			if started then
				pending_saves = pending_saves + 1
			end
		end,
	})

	vim.api.nvim_create_autocmd("InsertEnter", {
		group = group,
		callback = function()
			if restore_enabled() and saved == "ja" then
				run("set", "ja")
			end
		end,
	})

	vim.api.nvim_create_autocmd({ "CmdlineEnter", "CmdlineLeave" }, {
		group = group,
		callback = function()
			if not in_insert() then
				switch_to_en()
			end
		end,
	})

	local function on_normal_esc(_, typed)
		local esc = vim.keycode("<Esc>")
		if (typed == esc or typed == esc .. esc) and vim.fn.mode() == "n" then
			switch_to_en()
		end
	end
	if opts.normal_esc then
		vim.on_key(on_normal_esc, vim.api.nvim_create_namespace("imectl"))
	end

	if opts.focus_gained then
		vim.api.nvim_create_autocmd("FocusGained", {
			group = group,
			callback = function()
				if not vim.fn.mode():match("^[iRtc]") then
					switch_to_en()
				end
			end,
		})
	end
end

local function mark_psmux_pane()
	local pane = vim.env.TMUX_PANE
	if vim.fn.has("win32") ~= 1 or not vim.env.PSMUX_SESSION or not pane then
		return
	end
	local function set(...)
		local ok, job = pcall(vim.system, { "psmux", "set-option", ... })
		return ok and job or nil
	end
	set("-p", "-t", pane, "@imectl_nvim", "1")
	vim.api.nvim_create_autocmd("VimLeavePre", {
		group = vim.api.nvim_create_augroup("imectl_psmux", { clear = true }),
		callback = function()
			local job = set("-pu", "-t", pane, "@imectl_nvim")
			if job then
				job:wait(1000)
			end
		end,
	})
end

function M.setup(opts)
	opts = vim.tbl_extend("force", { restore = false, focus_gained = true, normal_esc = true }, opts or {})
	if opts.focus_gained then
		mark_psmux_pane()
	end
	vim.system(install_command(), { text = true }, function(res)
		vim.schedule(function()
			if res.code ~= 0 then
				vim.notify("imectl: failed to install\n" .. (res.stderr or ""), vim.log.levels.WARN)
				return
			end
			local bin = vim.trim(res.stdout)
			local ok = pcall(vim.system, { bin, "get" }, {}, function(get)
				if get.code == 0 then
					vim.schedule(function()
						register(bin, opts)
					end)
				end
			end)
			if not ok then
				vim.notify("imectl: cannot run " .. bin, vim.log.levels.WARN)
			end
		end)
	end)
end

return M
