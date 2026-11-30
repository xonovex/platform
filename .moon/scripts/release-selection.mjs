export function selectReleaseTasks(task, base, tasks, projects) {
  const projectIds = Object.keys(tasks).sort();
  if (projectIds.length === 0) {
    throw new Error(
      `No ${task} targets changed since ${base}. Choose a base before the intended release changes.`,
    );
  }

  const byId = new Map(projects.map((project) => [project.id, project]));
  return projectIds.map((id) => {
    const project = byId.get(id);
    if (project === undefined) throw new Error(`Unknown release project ${id}`);
    return {
      target: `${id}:${task}`,
      packageRoot: project.tags.includes("github-release")
        ? project.source.replace(/-github$/, "")
        : project.source,
    };
  });
}
