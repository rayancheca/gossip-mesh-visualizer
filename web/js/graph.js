export class ForceGraph {
    constructor(svgElement, container) {
        this.svg = d3.select(svgElement);
        this.container = container;
        this.nodes = [];
        this.links = [];
        this.nodeMap = new Map();
        this.linkMap = new Map();
        this.activeLinks = new Map();
        this.particles = [];

        this.width = container.clientWidth;
        this.height = container.clientHeight;

        this.colors = {
            alive: '#00ff88',
            suspect: '#ffaa00',
            dead: '#ff4444',
            left: '#666666',
        };

        this.setupSVG();
        this.setupSimulation();
        this.setupTooltip();

        window.addEventListener('resize', () => this.resize());
    }

    setupSVG() {
        this.svg.attr('width', this.width).attr('height', this.height);

        const defs = this.svg.append('defs');

        ['alive', 'suspect', 'dead'].forEach(state => {
            const filter = defs.append('filter')
                .attr('id', `glow-${state}`)
                .attr('x', '-50%').attr('y', '-50%')
                .attr('width', '200%').attr('height', '200%');
            filter.append('feGaussianBlur')
                .attr('stdDeviation', '4')
                .attr('result', 'blur');
            filter.append('feFlood')
                .attr('flood-color', this.colors[state])
                .attr('flood-opacity', '0.4');
            filter.append('feComposite')
                .attr('in2', 'blur')
                .attr('operator', 'in');
            const merge = filter.append('feMerge');
            merge.append('feMergeNode');
            merge.append('feMergeNode').attr('in', 'SourceGraphic');
        });

        this.zoomGroup = this.svg.append('g');

        const zoom = d3.zoom()
            .scaleExtent([0.3, 5])
            .on('zoom', (event) => {
                this.zoomGroup.attr('transform', event.transform);
            });
        this.svg.call(zoom);

        this.linkGroup = this.zoomGroup.append('g').attr('class', 'links');
        this.particleGroup = this.zoomGroup.append('g').attr('class', 'particles');
        this.nodeGroup = this.zoomGroup.append('g').attr('class', 'nodes');
    }

    setupSimulation() {
        this.simulation = d3.forceSimulation(this.nodes)
            .force('link', d3.forceLink(this.links).id(d => d.id).distance(80))
            .force('charge', d3.forceManyBody().strength(-200))
            .force('center', d3.forceCenter(this.width / 2, this.height / 2))
            .force('collision', d3.forceCollide().radius(30))
            .on('tick', () => this.tick());
    }

    setupTooltip() {
        this.tooltip = d3.select(this.container)
            .append('div')
            .attr('class', 'graph-tooltip');
    }

    addNode(id, state = 'alive') {
        if (this.nodeMap.has(id)) {
            this.updateNodeState(id, state);
            return;
        }

        const node = {
            id,
            state,
            x: this.width / 2 + (Math.random() - 0.5) * 100,
            y: this.height / 2 + (Math.random() - 0.5) * 100,
        };
        this.nodes.push(node);
        this.nodeMap.set(id, node);
        this.updateGraph();
    }

    removeNode(id) {
        if (!this.nodeMap.has(id)) return;
        this.nodeMap.delete(id);
        this.nodes = this.nodes.filter(n => n.id !== id);
        this.links = this.links.filter(l => l.source.id !== id && l.target.id !== id);
        this.updateGraph();
    }

    updateNodeState(id, newState) {
        const node = this.nodeMap.get(id);
        if (!node) return;
        node.state = newState;
        this.updateNodeVisuals();
    }

    addCommunication(fromId, toId, type) {
        const linkKey = [fromId, toId].sort().join('-');

        if (!this.linkMap.has(linkKey)) {
            const source = this.nodeMap.get(fromId);
            const target = this.nodeMap.get(toId);
            if (!source || !target) return;

            const link = { source: fromId, target: toId, key: linkKey };
            this.links.push(link);
            this.linkMap.set(linkKey, link);
            this.updateGraph();
        }

        this.activeLinks.set(linkKey, Date.now());
        this.animateParticle(fromId, toId, type);
    }

    animateParticle(fromId, toId, type) {
        const source = this.nodeMap.get(fromId);
        const target = this.nodeMap.get(toId);
        if (!source || !target) return;

        const colors = {
            ping: '#00d4ff',
            ack: '#00ff88',
            ping_req: '#ffaa00',
        };
        const color = colors[type] || '#00d4ff';

        const particle = this.particleGroup.append('circle')
            .attr('class', 'message-particle')
            .attr('r', 3)
            .attr('fill', color)
            .attr('cx', source.x)
            .attr('cy', source.y)
            .attr('opacity', 0.9);

        particle.transition()
            .duration(300)
            .attr('cx', target.x)
            .attr('cy', target.y)
            .attr('opacity', 0)
            .attr('r', 1)
            .remove();
    }

    updateGraph() {
        this.simulation.nodes(this.nodes);
        this.simulation.force('link').links(this.links);
        this.simulation.alpha(0.3).restart();

        // Links
        const linkSel = this.linkGroup.selectAll('.link-line')
            .data(this.links, d => d.key);

        linkSel.exit().transition().duration(300).attr('opacity', 0).remove();

        linkSel.enter()
            .append('line')
            .attr('class', 'link-line')
            .attr('opacity', 0)
            .transition().duration(300)
            .attr('opacity', 0.3);

        // Nodes
        const nodeSel = this.nodeGroup.selectAll('.node-group')
            .data(this.nodes, d => d.id);

        nodeSel.exit().transition().duration(300)
            .attr('opacity', 0)
            .attr('transform', d => `translate(${d.x},${d.y}) scale(0)`)
            .remove();

        const nodeEnter = nodeSel.enter()
            .append('g')
            .attr('class', 'node-group')
            .attr('opacity', 0)
            .call(d3.drag()
                .on('start', (event, d) => this.dragStart(event, d))
                .on('drag', (event, d) => this.dragging(event, d))
                .on('end', (event, d) => this.dragEnd(event, d)))
            .on('mouseover', (event, d) => this.showTooltip(event, d))
            .on('mouseout', () => this.hideTooltip());

        nodeEnter.append('circle')
            .attr('class', 'node-glow')
            .attr('r', 18)
            .attr('fill', d => this.colors[d.state])
            .attr('opacity', 0.15);

        nodeEnter.append('circle')
            .attr('class', 'node-circle')
            .attr('r', 12)
            .attr('fill', d => this.colors[d.state])
            .attr('stroke', d => this.colors[d.state])
            .attr('stroke-width', 2)
            .attr('fill-opacity', 0.2);

        nodeEnter.append('text')
            .attr('class', 'node-label')
            .attr('dy', 24)
            .text(d => d.id);

        nodeEnter.transition().duration(500)
            .attr('opacity', 1);

        this.updateNodeVisuals();
    }

    updateNodeVisuals() {
        this.nodeGroup.selectAll('.node-group').each((d, i, nodes) => {
            const group = d3.select(nodes[i]);

            group.select('.node-circle')
                .transition().duration(500)
                .attr('fill', this.colors[d.state])
                .attr('stroke', this.colors[d.state]);

            group.select('.node-glow')
                .transition().duration(500)
                .attr('fill', this.colors[d.state])
                .attr('opacity', d.state === 'dead' ? 0 : 0.15);
        });
    }

    tick() {
        this.linkGroup.selectAll('.link-line')
            .attr('x1', d => d.source.x)
            .attr('y1', d => d.source.y)
            .attr('x2', d => d.target.x)
            .attr('y2', d => d.target.y);

        this.nodeGroup.selectAll('.node-group')
            .attr('transform', d => `translate(${d.x},${d.y})`);

        // Fade old active links
        const now = Date.now();
        this.linkGroup.selectAll('.link-line').each((d, i, nodes) => {
            const line = d3.select(nodes[i]);
            const lastActive = this.activeLinks.get(d.key);
            if (lastActive && now - lastActive < 500) {
                line.attr('stroke', '#00d4ff').attr('stroke-width', 1.5).attr('opacity', 0.8);
            } else {
                line.attr('stroke', '#1e2d4a').attr('stroke-width', 0.5).attr('opacity', 0.3);
            }
        });
    }

    showTooltip(event, d) {
        const members = this.links.filter(l =>
            l.source.id === d.id || l.target.id === d.id
        ).length;

        this.tooltip
            .html(`
                <div class="tt-id" style="color:${this.colors[d.state]}">${d.id}</div>
                <div class="tt-row">State: ${d.state}</div>
                <div class="tt-row">Connections: ${members}</div>
            `)
            .classed('visible', true)
            .style('left', (event.offsetX + 15) + 'px')
            .style('top', (event.offsetY - 10) + 'px');
    }

    hideTooltip() {
        this.tooltip.classed('visible', false);
    }

    dragStart(event, d) {
        if (!event.active) this.simulation.alphaTarget(0.1).restart();
        d.fx = d.x;
        d.fy = d.y;
    }

    dragging(event, d) {
        d.fx = event.x;
        d.fy = event.y;
    }

    dragEnd(event, d) {
        if (!event.active) this.simulation.alphaTarget(0);
        d.fx = null;
        d.fy = null;
    }

    resize() {
        this.width = this.container.clientWidth;
        this.height = this.container.clientHeight;
        this.svg.attr('width', this.width).attr('height', this.height);
        this.simulation.force('center', d3.forceCenter(this.width / 2, this.height / 2));
        this.simulation.alpha(0.1).restart();
    }
}
